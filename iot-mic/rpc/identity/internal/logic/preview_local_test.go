package logic

import (
	"crypto/rand"
	"os"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// TestLocalPermissionPreview 只在强制回滚事务内插入合成数据，不读取既有账号和授权。
func TestLocalPermissionPreview(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_PREVIEW_TEST") != "1" {
		t.Skip("仅显式开启时访问本机开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开本机开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启测试事务")
	}
	// 即使中途失败也强制回滚。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("测试事务回滚失败")
		}
	}()
	var dbName string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&dbName) != nil || dbName != "iot_szld_v2" {
		t.Fatal("开发库不匹配")
	}
	// 合成主键使用独立雪花编号的负数，覆盖历史非正数主键。
	next := func() int64 { return -idgen.Identity() }
	// 只插入本次构造的测试记录，出错时仅上报测试行号。
	insert := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			t.Fatal("构造预览样本失败")
		}
	}
	user, role, group, permission, device := next(), next(), next(), next(), next()
	resource := rand.Text()
	action := resource + ".view"
	insert(`INSERT INTO identity.sys_user(id,client,username,display_name,enabled) VALUES ($1,'web',$2,'合成测试',true)`, user, rand.Text())
	insert(`INSERT INTO identity.sys_role(id,client,code,name,device_scope,enabled) VALUES ($1,'web',$2,'测试角色','selected',true)`, role, rand.Text())
	insert(`INSERT INTO identity.sys_group(id,client,code,name,enabled) VALUES ($1,'web',$2,'测试来源',true)`, group, rand.Text())
	insert(`INSERT INTO identity.sys_permission(id,client,code,name,resource,action,enabled) VALUES ($1,'web',$2,'测试动作',$3,'view',true)`, permission, action, resource)
	insert(`INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES ($1,'web',$2,$3)`, next(), user, role)
	insert(`INSERT INTO identity.sys_user_group(id,client,user_id,group_id) VALUES ($1,'web',$2,$3)`, next(), user, group)
	insert(`INSERT INTO identity.sys_group_role(id,client,group_id,role_id) VALUES ($1,'web',$2,$3)`, next(), group, role)
	insert(`INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id) VALUES ($1,'web',$2,$3)`, next(), role, permission)
	req := &pb.PreviewPermissionRequest{Client: "web", UserId: user, Action: action}
	// 用同一事务观察授权变更，避免读取其他连接的业务数据。
	check := func(reason string) *pb.PreviewPermissionReply {
		t.Helper()
		out, err := previewPermission(ctx, tx, req)
		if err != nil || out.ReasonCode != reason || out.Allowed != (reason == "allowed") {
			t.Fatalf("预览判定未满足预期 %s", reason)
		}
		return out
	}
	out := check("allowed")
	if len(out.Roles) != 1 || len(out.Roles[0].Sources) != 2 || out.Roles[0].Sources[0].Kind != "direct" || out.Roles[0].Sources[1].GetGroupId() != group {
		t.Fatal("同一角色未保留直授与组授权两个来源")
	}
	// 直接在查询层使用合成动作验证 V2 设备函数，不复用开发库中已存在的动作定义。
	req.DeviceId = &device
	check("scope_denied")
	insert(`INSERT INTO identity.sys_role_device(id,client,role_id,device_id) VALUES ($1,'web',$2,$3)`, next(), role, device)
	check("allowed")
	req.WriteFields = []string{"name"}
	check("fields_denied")
	insert(`INSERT INTO identity.sys_role_field(id,client,role_id,field_code,access_level) VALUES ($1,'web',$2,'name','write')`, next(), role)
	if len(check("allowed").ReadableFields) != 1 {
		t.Fatal("缺少已授权的可读字段")
	}
	// 新建或导入设备时没有现有设备编号，但仍需同一角色覆盖全部设备和全部字段。
	req.DeviceId = nil
	req.Action = "device.create"
	insert(`INSERT INTO identity.sys_permission(id,client,code,name,resource,action,enabled) VALUES ($1,'web','device.create','合成动作','device','create',true) ON CONFLICT DO NOTHING`, next())
	insert(`INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id) SELECT $1,'web',$2,id FROM identity.sys_permission WHERE client='web' AND code='device.create' AND enabled`, next(), role)
	check("scope_denied")
	insert(`UPDATE identity.sys_role SET device_scope='all' WHERE id=$1`, role)
	check("allowed")
	req.WriteFields = []string{"name", "sn"}
	check("fields_denied")
}
