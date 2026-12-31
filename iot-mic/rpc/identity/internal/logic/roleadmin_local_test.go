package logic

import (
	"crypto/rand"
	"os"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalRoleAdmin 在独立回滚事务验证直授、组授权去重以及精准撤权。
func TestLocalRoleAdmin(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_ROLE_TEST") != "1" {
		t.Skip("仅显式开启后访问本机开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("本机开发库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法建立开发库事务")
	}
	// 任意断言失败也要回滚合成授权数据。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("角色测试事务回滚失败")
		}
	}()
	var name string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&name) != nil || name != "iot_szld_v2" {
		t.Fatal("开发库不匹配")
	}
	actor, user, group, role := newID(), newID(), newID(), newID()
	// 仅构造本次测试所需的随机账号、组及无权限角色。
	exec := func(stmt string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatal("合成授权数据失败")
		}
	}
	exec(`INSERT INTO identity.sys_user(id,client,username,display_name,enabled)
          VALUES ($1,'web',$2,'测试账号',true),($3,'web',$4,'操作者',true)`, user, rand.Text(), actor, rand.Text())
	exec(`INSERT INTO identity.sys_group(id,client,code,name,enabled) VALUES ($1,'web',$2,'来源组',true)`, group, rand.Text())
	exec(`INSERT INTO identity.sys_role(id,client,code,name,enabled) VALUES ($1,'web',$2,'测试角色',true)`, role, rand.Text())
	exec(`INSERT INTO identity.sys_user_group(id,client,user_id,group_id) VALUES ($1,'web',$2,$3)`, newID(), user, group)
	exec(`INSERT INTO identity.sys_group_role(id,client,group_id,role_id) VALUES ($1,'web',$2,$3)`, newID(), group, role)
	exec(`INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES ($1,'web',$2,$3)`, newID(), user, role)
	exec(`UPDATE identity.sys_user SET password_hash=$2 WHERE id=$1`, actor, rand.Text())
	exec(`INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES ($1,'web',$2,$3)`, newID(), actor, role)
	// 对比撤权前后的授权来源，不能误删组角色。
	assertSources := func(direct bool) {
		t.Helper()
		result, err := roleBindings(ctx, tx, "web", user, false)
		if err != nil || len(result.Items) != 1 {
			t.Fatalf("角色去重失败 %v", err)
		}
		item := result.Items[0]
		if item.Role.Id != role || item.Direct != direct || len(item.Groups) != 1 || item.Groups[0].GroupId != group || !item.Groups[0].Enabled {
			t.Fatal("授权来源错误")
		}
	}
	assertSources(true)
	// 非全量管理员不能借替换直授给自己增加全部设备权限，跨端角色也不能破坏旧绑定。
	high, mini := newID(), newID()
	exec(`INSERT INTO identity.sys_role(id,client,code,name,enabled,device_scope)
          VALUES ($1,'web',$2,'全部设备',true,'all'),($3,'mini',$4,'跨端角色',true,'none')`, high, rand.Text(), mini, rand.Text())
	self := &pb.RoleAdminReplaceRequest{ActorId: actor, Client: "web", Id: actor, Roles: &pb.RoleAdminRoleSet{RoleIds: []int64{high}}}
	if err := replaceRoleBindings(ctx, tx, self, false, &pb.AdminChange{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("未拒绝越权自授")
	}
	cross := &pb.RoleAdminReplaceRequest{ActorId: actor, Client: "web", Id: user, Roles: &pb.RoleAdminRoleSet{RoleIds: []int64{mini}}}
	if err := replaceRoleBindings(ctx, tx, cross, false, &pb.AdminChange{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("未拒绝跨端角色")
	}
	assertSources(true)
	req := &pb.RoleAdminReplaceRequest{ActorId: actor, Client: "web", Id: user, Roles: &pb.RoleAdminRoleSet{}}
	change := &pb.AdminChange{}
	if err := replaceRoleBindings(ctx, tx, req, false, change); err != nil {
		t.Fatalf("撤销直授失败 %v", err)
	}
	if len(change.RemovedIds) != 1 || change.RemovedIds[0] != role || len(change.AddedIds) != 0 {
		t.Fatal("撤销直授的审计差异错误")
	}
	assertSources(false)
	if err := replaceRoleBindings(ctx, tx, &pb.RoleAdminReplaceRequest{ActorId: actor, Client: "web", Id: group, Roles: &pb.RoleAdminRoleSet{}}, true, &pb.AdminChange{}); err != nil {
		t.Fatalf("撤销组角色失败 %v", err)
	}
	result, err := roleBindings(ctx, tx, "web", user, false)
	if err != nil || len(result.Items) != 0 {
		t.Fatal("撤销组角色后仍有授权")
	}
	req.Roles.RoleIds = []int64{role}
	if err := replaceRoleBindings(ctx, tx, req, false, change); err != nil || len(change.AddedIds) != 1 || change.AddedIds[0] != role {
		t.Fatal("合法直授未写入或审计差异错误")
	}
	if err := replaceRoleBindings(ctx, tx, req, false, &pb.AdminChange{}); err != nil {
		t.Fatal("重复提交相同集合不得产生重复关联")
	}
	// 成员另有超出操作者上限的直授时，不能借编辑普通组的角色向该成员间接增权或撤权。
	exec(`INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES ($1,'web',$2,$3)`, newID(), user, high)
	groupReq := &pb.RoleAdminReplaceRequest{ActorId: actor, Client: "web", Id: group, Roles: &pb.RoleAdminRoleSet{RoleIds: []int64{role}}}
	if err := replaceRoleBindings(ctx, tx, groupReq, true, &pb.AdminChange{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("未拒绝向高权限成员间接授予组角色")
	}
	exec(`INSERT INTO identity.sys_group_role(id,client,group_id,role_id) VALUES ($1,'web',$2,$3)`, newID(), group, role)
	if err := replaceRoleBindings(ctx, tx, groupReq, true, &pb.AdminChange{}); err != nil {
		t.Fatal("组角色集合不变时不应视为修改成员授权")
	}
	groupReq.Roles.RoleIds = nil
	if err := replaceRoleBindings(ctx, tx, groupReq, true, &pb.AdminChange{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("未拒绝间接撤销高权限成员的组角色")
	}
	unchanged, err := roleBindings(ctx, tx, "web", group, true)
	if err != nil || len(unchanged.Items) != 1 || unchanged.Items[0].Role.Id != role {
		t.Fatal("越权撤销不应改变原组角色")
	}
}
