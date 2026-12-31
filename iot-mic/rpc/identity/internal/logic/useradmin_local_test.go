package logic

import (
	"crypto/rand"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalUserAdmin 仅在本机 V2 回滚事务中验证合成账号的手机验证、资料和启用条件。
func TestLocalUserAdmin(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_USER_TEST") != "1" {
		t.Skip("仅在显式启用时使用开发库回滚事务")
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
		t.Fatal("无法启动测试事务")
	}
	// 合成数据只在当前测试事务内可见。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("测试事务回滚失败")
		}
	}()
	var dbName string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&dbName) != nil || dbName != "iot_szld_v2" {
		t.Fatal("开发库不匹配")
	}
	actor, id := newID(), -newID()
	original := "+" + strconv.FormatInt(newID(), 10)
	changed := "+" + strconv.FormatInt(newID(), 10)
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user(id,client,username,display_name,mobile,mobile_verified_at) VALUES
 ($1,'web',$2,'测试人员',$4,NULL),($3,'mini',NULL,'小程序',$4,now())`, actor, rand.Text(), id, original); err != nil {
		t.Fatal("合成账号初始化失败")
	}
	if _, err := readAdminUser(ctx, tx, "web", id); status.Code(err) != codes.NotFound {
		t.Fatal("跨入口查询应当失败")
	}
	if err := requireAssignedRole(ctx, tx, "web", actor); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("无角色账号不得审批")
	}
	role, group := newID(), newID()
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,enabled)VALUES($1,'web',$2,'测试角色',true)`, role, rand.Text()); err != nil {
		t.Fatal("合成角色初始化失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_group(id,client,code,name,enabled)VALUES($1,'web',$2,'测试组',false)`, group, rand.Text()); err != nil {
		t.Fatal("合成组初始化失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user_group(id,client,user_id,group_id)VALUES($1,'web',$2,$3)`, newID(), actor, group); err != nil {
		t.Fatal("加入合成组失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_group_role(id,client,group_id,role_id)VALUES($1,'web',$2,$3)`, newID(), group, role); err != nil {
		t.Fatal("合成组授权失败")
	}
	if err := requireAssignedRole(ctx, tx, "web", actor); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("停用组不能提供审批所需角色")
	}
	if _, err := tx.ExecContext(ctx, `UPDATE identity.sys_group SET enabled=true WHERE client='web' AND id=$1`, group); err != nil || requireAssignedRole(ctx, tx, "web", actor) != nil {
		t.Fatal("应识别启用组角色")
	}
	// 模拟上传动作已经独立写入头像，普通资料保存不得清空。
	if _, err := tx.ExecContext(ctx, "INSERT INTO identity.sys_user_profile(id,client,user_id,avatar_key) VALUES ($1,'mini',$2,'test/avatar.png')", newID(), id); err != nil {
		t.Fatal("合成头像初始化失败")
	}
	in := &pb.UserAdminUpdateRequest{ActorId: actor, Client: "mini", Id: id, DisplayName: "小程序", Profile: &pb.UserAdminProfile{EmployeeNo: "001", Remark: "仅管理端"}}
	if _, err := editAdminUser(ctx, tx, in); err != nil {
		t.Fatal("省略手机号的资料更新失败")
	}
	detail, err := readAdminUser(ctx, tx, "mini", id)
	if err != nil || !detail.User.MobileVerified || detail.User.Mobile != original || detail.Profile.GetEmployeeNo() != "001" || detail.Profile.GetAvatarKey() != "test/avatar.png" {
		t.Fatal("省略手机号应保留验证且资料可读")
	}
	in.Mobile, in.Profile = &original, nil
	if delta, err := editAdminUser(ctx, tx, in); err != nil || len(delta.ChangedFields) != 0 {
		t.Fatal("原号码重复提交不应产生差异")
	}
	in.Mobile = &changed
	delta, err := editAdminUser(ctx, tx, in)
	if err != nil || !slices.Equal(delta.ChangedFields, []string{"mobile", "mobileVerified"}) {
		t.Fatal("变更手机号的审计字段不匹配")
	}
	detail, err = readAdminUser(ctx, tx, "mini", id)
	if err != nil || detail.User.MobileVerified || detail.User.Mobile != changed || detail.Profile.GetRemark() != "仅管理端" {
		t.Fatal("变更手机号应清除验证且保留原资料")
	}
}
