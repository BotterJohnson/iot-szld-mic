package logic

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalGroupAdmin 在本机 V2 的回滚事务中检查祖先环、跨端和成员全量替换。
func TestLocalGroupAdmin(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_GROUP_TEST") != "1" {
		t.Skip("仅在显式开启时连接开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("开发库事务不可用")
	}
	// 即使断言失败也要回滚合成数据。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("组测试事务回滚失败")
		}
	}()
	var dbName string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&dbName) != nil || dbName != "iot_szld_v2" {
		t.Fatal("开发库不匹配")
	}
	root, child, leaf := newID(), newID(), newID()
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_group(id,client,parent_id,code,name)
    VALUES ($1,'web',NULL,$4,'根'),($2,'web',$1,$5,'子'),($3,'web',$2,$6,'孙')`, root, child, leaf, rand.Text(), rand.Text(), rand.Text()); err != nil {
		t.Fatal("构造层级失败")
	}
	if err = validateGroupParent(ctx, tx, "web", root, &leaf); status.Code(err) != codes.InvalidArgument {
		t.Fatal("移动到孙组应拒绝")
	}
	if err = validateGroupParent(ctx, tx, "web", child, &child); status.Code(err) != codes.InvalidArgument {
		t.Fatal("自引用应拒绝")
	}
	if err = validateGroupParent(ctx, tx, "mini", leaf, &root); status.Code(err) != codes.InvalidArgument {
		t.Fatal("跨端应拒绝")
	}
	if err = validateGroupParent(ctx, tx, "web", leaf, &root); err != nil {
		t.Fatal("同端上移应允许")
	}
	first, second := newID(), newID()
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user(id,client,username,display_name)
        VALUES ($1,'web',$3,'甲'),($2,'web',$4,'乙')`, first, second, rand.Text(), rand.Text()); err != nil {
		t.Fatal("构造用户失败")
	}
	if err = replaceGroupUsers(ctx, tx, "web", root, first, []int64{first, first, second}); err != nil {
		t.Fatal("批量写入应去重")
	}
	if err = replaceGroupUsers(ctx, tx, "web", root, first, []int64{newID()}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("不存在的成员应拒绝")
	}
	var count int
	if tx.QueryRowContext(ctx, `SELECT count(*) FROM identity.sys_user_group WHERE group_id=$1`, root).Scan(&count) != nil || count != 2 {
		t.Fatal("非法写入不能清除原关联")
	}
	if err = replaceGroupUsers(ctx, tx, "web", root, first, []int64{}); err != nil {
		t.Fatal("显式清空应成功")
	}
	if tx.QueryRowContext(ctx, `SELECT count(*) FROM identity.sys_user_group WHERE group_id=$1`, root).Scan(&count) != nil || count != 0 {
		t.Fatal("成员未清空")
	}
	// 低权限操作者即使能维护空组，也不得借该组变更高权限账号的角色来源。
	low, high := newID(), newID()
	if _, err = tx.ExecContext(ctx, `UPDATE identity.sys_user SET enabled=true,password_hash='test-only' WHERE id IN ($1,$2)`, first, second); err != nil {
		t.Fatal("合成账号启用失败")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,device_scope,enabled)
		VALUES ($1,'web',$3,'普通','none',true),($2,'web',$4,'高权限','all',true)`, low, high, rand.Text(), rand.Text()); err != nil {
		t.Fatal("构造授权上限失败")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user_role(id,client,user_id,role_id)
		VALUES ($1,'web',$3,$5),($2,'web',$4,$6)`, newID(), newID(), first, second, low, high); err != nil {
		t.Fatal("构造直接角色失败")
	}
	if err = replaceCheckedGroupUsers(ctx, tx, "web", root, first, []int64{second}, []int64{second}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("低权操作者不能加入高权限用户")
	}
	if tx.QueryRowContext(ctx, `SELECT count(*) FROM identity.sys_user_group WHERE group_id=$1`, root).Scan(&count) != nil || count != 0 {
		t.Fatal("越权新增不得先写后拒绝")
	}
	if err = replaceGroupUsers(ctx, tx, "web", root, first, []int64{second}); err != nil {
		t.Fatal("构造现有成员失败")
	}
	if err = replaceCheckedGroupUsers(ctx, tx, "web", root, first, nil, []int64{second}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("低权操作者不能移除高权限用户")
	}
	testOrganizationReader(t, tx, first, second, low, root, child, leaf)
}

// testOrganizationReader 通过两个 RPC 验证不同深度分支、非叶子组挂人，以及替换数据来源后仍由本地授权。
func testOrganizationReader(t *testing.T, tx *sql.Tx, actor, member, role, root, child, leaf int64) {
	ctx := t.Context()
	short := newID()
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_group(id,client,parent_id,code,name) VALUES ($1,'web',$2,$3,'短分支')`, short, root, rand.Text()); err != nil {
		t.Fatal("构造不等深分支失败")
	}
	if err := replaceGroupUsers(ctx, tx, "web", leaf, actor, []int64{actor}); err != nil {
		t.Fatal("构造叶子节点直属成员失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_permission(id,client,code,name,resource,action,enabled)
		VALUES ($1,'web','group.read','读取组','group','read',true) ON CONFLICT (client,code) DO NOTHING`, newID()); err != nil {
		t.Fatal("准备读取动作失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id)
		SELECT $1,'web',$2,id FROM identity.sys_permission WHERE client='web' AND code='group.read' AND enabled`, newID(), role); err != nil {
		t.Fatal("绑定读取动作失败")
	}
	read := organizationRead{ctx: ctx, permissions: tx, reader: localOrganizationReader{db: tx}}
	groups := &ListGroupsLogic{organizationRead: read}
	members := &ListGroupMembersLogic{organizationRead: read}
	query := &pb.GroupAdminListGroupsRequest{Client: "web", ActorId: actor}
	direct := &pb.GroupAdminListGroupMembersRequest{Client: "web", ActorId: actor, Id: root}
	list, err := groups.ListGroups(query)
	if err != nil {
		t.Fatal("读取本地组织树失败")
	}
	nodes := make(map[int64]*pb.GroupAdminItem)
	for _, g := range list.Items {
		nodes[g.Id] = g
	}
	if nodes[root] == nil || nodes[root].ParentId != nil || nodes[root].MemberCount != 1 ||
		nodes[short].GetParentId() != root || nodes[child].GetParentId() != root || nodes[leaf].GetParentId() != child || nodes[leaf].GetMemberCount() != 1 {
		t.Fatal("分支关系或直属人数错误")
	}
	if got, err := members.ListGroupMembers(direct); err != nil || len(got.UserIds) != 1 || got.UserIds[0] != member {
		t.Fatal("有下级组的节点应只返回直属成员")
	}
	direct.Id = short
	if got, err := members.ListGroupMembers(direct); err != nil || len(got.UserIds) != 0 {
		t.Fatal("空组应返回空成员列表")
	}
	direct.Id = newID()
	if _, err := members.ListGroupMembers(direct); status.Code(err) != codes.NotFound {
		t.Fatal("不存在的组应返回未找到")
	}
	stub := &groupReaderStub{group: root, member: actor}
	groups.reader, members.reader = stub, stub
	direct.Id = root
	if got, err := groups.ListGroups(query); err != nil || len(got.Items) != 1 || got.Items[0].Id != root {
		t.Fatal("替换读取器后仍应返回组列表")
	}
	if got, err := members.ListGroupMembers(direct); err != nil || len(got.UserIds) != 1 || got.UserIds[0] != actor {
		t.Fatal("替换读取器后仍应返回直属成员编号")
	}
	query.ActorId, direct.ActorId = member, member
	if _, err := groups.ListGroups(query); status.Code(err) != codes.PermissionDenied {
		t.Fatal("读取器不能授予成员查看组织的权限")
	}
	if _, err := members.ListGroupMembers(direct); status.Code(err) != codes.PermissionDenied || stub.calls != 2 {
		t.Fatal("未授权请求不得调用读取器")
	}
}

// groupReaderStub 提供与本地数据不同的已知结果，记录实际读取次数。
type groupReaderStub struct {
	group, member int64
	calls         int
}

// Groups 返回唯一节点，检查入口参数保持不变。
func (r *groupReaderStub) Groups(_ context.Context, client string) ([]*pb.GroupAdminItem, error) {
	r.calls++
	if client != "web" {
		return nil, sql.ErrNoRows
	}
	return []*pb.GroupAdminItem{{Id: r.group, Client: client, MemberCount: 1}}, nil
}

// DirectMembers 只返回指定入口和组的直属编号。
func (r *groupReaderStub) DirectMembers(_ context.Context, client string, id int64) ([]int64, error) {
	r.calls++
	if client != "web" || id != r.group {
		return nil, sql.ErrNoRows
	}
	return []int64{r.member}, nil
}
