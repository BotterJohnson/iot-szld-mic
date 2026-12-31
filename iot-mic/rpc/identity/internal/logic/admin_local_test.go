package logic

import (
	"crypto/rand"
	"os"
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalAdminAuthority 只使用本次事务的随机用户、组和角色，核对来源、授予上限和停用后实时撤权。
func TestLocalAdminAuthority(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_ADMIN_TEST") != "1" {
		t.Skip("需显式启用开发库权限事务测试")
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
		t.Fatal("本机事务不可用")
	}
	// 测试成功或失败一律回滚。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("合成授权回滚失败")
		}
	}()
	var name string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&name); err != nil || name != "iot_szld_v2" {
		t.Fatal("非目标数据库")
	}
	// 只写本次合成 ID，遇到冲突立即终止，不复用已有记录。
	insert := func(statement string, args ...any) {
		if _, err := tx.ExecContext(ctx, statement, args...); err != nil {
			t.Fatal("构建授权样本失败", adminError(err))
		}
	}
	actor, group, role, permission, target := newID(), newID(), newID(), newID(), newID()
	code := "test_" + rand.Text()
	action := code + ".read"
	insert("INSERT INTO identity.sys_user(id,client,username,display_name,password_hash,enabled) VALUES($1,'web',$2,'合成账号','unusable',true)", actor, code)
	insert("INSERT INTO identity.sys_role(id,client,code,name,device_scope,enabled) VALUES($1,'web',$2,'合成角色','selected',true),($3,'web',$4,'高权限角色','all',true)", role, code, target, code+"_other")
	insert("INSERT INTO identity.sys_group(id,client,code,name,enabled) VALUES($1,'web',$2,'合成组',true)", group, code)
	insert("INSERT INTO identity.sys_permission(id,client,code,resource,action,name,enabled) VALUES($1,'web',$2,$3,'read','合成动作',true)", permission, action, code)
	insert("INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id) VALUES($1,'web',$2,$3)", newID(), role, permission)
	insert("INSERT INTO identity.sys_user_group(id,client,user_id,group_id) VALUES($1,'web',$2,$3)", newID(), actor, group)
	insert("INSERT INTO identity.sys_group_role(id,client,group_id,role_id) VALUES($1,'web',$2,$3)", newID(), group, role)
	insert("INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES($1,'web',$2,$3)", newID(), actor, role)
	roles, groups, err := actionSources(ctx, tx, actor, action)
	if err != nil || !slices.Equal(roles, []int64{role}) || !slices.Equal(groups, []int64{group}) {
		t.Fatal("直接和组授权来源去重错误", err)
	}
	if err := checkGrantRole(ctx, tx, actor, "web", target); err == nil {
		t.Fatal("普通角色可编辑全部设备角色")
	}
	// 用本次独占动作隔离既有管理员，只检查当前事务内的合成用户。
	hash, err := password.Hash(rand.Text())
	if err != nil {
		t.Fatal("创建测试摘要失败")
	}
	negative := -newID()
	insert("INSERT INTO identity.sys_user(id,client,username,display_name,password_hash,enabled) VALUES($1,'web',$2,'合成目标',$3,true)", negative, code+"_invalid", hash)
	insert("INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES($1,'web',$2,$3)", newID(), negative, role)
	if err := requireAdminWithActions(ctx, tx, []string{action}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("负 ID 或摘要损坏的用户不得作为最后一名管理员")
	}
	insert("UPDATE identity.sys_user SET password_hash=$2 WHERE id=$1", actor, hash)
	if err := requireAdminWithActions(ctx, tx, []string{action}); err != nil {
		t.Fatal("可登录且有完整权限的管理员被拒绝", err)
	}
	if err := requireAdminWithActions(ctx, tx, []string{action, code + ".missing"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("权限不完整的用户不得作为最后一名管理员")
	}
	if err := checkGrantUsers(ctx, tx, actor, "web", []int64{actor, negative}); err != nil {
		t.Fatal("授权同级用户应允许调整组成员", err)
	}
	insert("INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES($1,'web',$2,$3)", newID(), negative, target)
	if err := checkGrantUsers(ctx, tx, actor, "web", []int64{actor, negative}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("混入高权限用户时应拒绝整批组成员变化")
	}
	insert("DELETE FROM identity.sys_user_role WHERE user_id=$1 AND role_id=$2", actor, role)
	grants, err := actorGrants(ctx, tx, actor)
	if err != nil || !grants.has(action) {
		t.Fatal("撤销直接授权误伤组授权", adminError(err))
	}
	// 组授权仍有效时，空清单不提供设备。加入合成设备后只取该角色的可读字段。
	if len(grants.scopesFor(action)) != 0 {
		t.Fatal("空设备清单应隐藏全部设备")
	}
	deviceID := -newID()
	insert("INSERT INTO identity.sys_role_device(id,client,role_id,device_id) VALUES($1,'web',$2,$3)", newID(), role, deviceID)
	insert("INSERT INTO identity.sys_role_field(id,client,role_id,field_code,access_level) VALUES($1,'web',$2,'version','read')", newID(), role)
	grants, err = actorGrants(ctx, tx, actor)
	scope := grants.scopesFor(action)
	if err != nil || len(scope) != 1 || scope[0].All || !slices.Equal(scope[0].DeviceIds, []int64{deviceID}) ||
		!slices.Equal(scope[0].ReadableFields, []string{"firmware_version"}) {
		t.Fatal("组角色的设备清单与旧版固件字段授权未生效")
	}
	// 批次放行后，身份服务必须按目标的实时角色范围校验，组撤权后下一次禁止领取。
	insert(`INSERT INTO identity.sys_permission(id,client,code,name,resource,action,enabled) VALUES ($1,'web','firmware.upgrade','合成升级','firmware','upgrade',true) ON CONFLICT DO NOTHING`, newID())
	insert(`INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id) SELECT $1,'web',$2,id FROM identity.sys_permission WHERE client='web' AND code='firmware.upgrade' AND enabled`, newID(), role)
	allowed, err := upgradeGrant(ctx, tx, actor, deviceID)
	if err != nil || !allowed {
		t.Fatal("放行人缺少组授权")
	}
	allowed, err = upgradeGrant(ctx, tx, actor, deviceID-1)
	if err != nil || allowed {
		t.Fatal("升级授权不能扩展至其他设备")
	}
	insert("UPDATE identity.sys_group SET enabled=false WHERE id=$1", group)
	allowed, err = upgradeGrant(ctx, tx, actor, deviceID)
	if err != nil || allowed {
		t.Fatal("组撤权后不能领取升级")
	}
	grants, err = actorGrants(ctx, tx, actor)
	if err != nil || len(grants.scopesFor(action)) != 0 {
		t.Fatal("组停用后仍有设备读取范围")
	}
	if err := requireAdminWithActions(ctx, tx, []string{action}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("仅有停用组授权的用户不得作为最后一名管理员")
	}
	roles, groups, err = actionSources(ctx, tx, actor, action)
	if err != nil || len(roles) != 0 || len(groups) != 0 {
		t.Fatal("组停用后授权来源未及时收回")
	}
}
