package logic

import (
	"crypto/rand"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalGrantAdmin 用独立回滚事务核对范围替换和清空，测试角色不关联真实用户。
func TestLocalGrantAdmin(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_GRANT_TEST") != "1" {
		t.Skip("仅在明确开启时使用开发库事务")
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
		t.Fatal("开发库事务不可用")
	}
	// 无论测试是否通过都撤销全部合成数据。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("授权测试回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("开发库不匹配")
	}
	role := newID()
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,enabled) VALUES ($1,'web',$2,'合成角色',true)`, role, rand.Text()); err != nil {
		t.Fatal("合成角色失败")
	}
	in := &pb.GrantAdminReplaceScopeRequest{ActorId: newID(), Client: "web", RoleId: role, DeviceScope: "selected", Devices: &pb.GrantAdminDeviceSet{DeviceIds: []int64{0, -9, 5}}}
	// 未授权主体走真实 RPC 业务逻辑，须在尝试读取或更新角色前结束写事务。
	deps := &svc.ServiceContext{DB: db}
	if _, err := NewReplaceRoleDeviceScopeLogic(ctx, deps).ReplaceRoleDeviceScope(in); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("未授权设备范围写入应被拒绝，实际状态 %v", status.Code(err))
	}
	if err := saveGrantScope(ctx, tx, in); err != nil {
		t.Fatal("设备范围写入失败")
	}
	got, err := readGrantScope(ctx, tx, "web", role)
	if err != nil || got.DeviceScope != "selected" || !slices.Equal(got.DeviceIds, []int64{-9, 0, 5}) {
		t.Fatal("选中范围未正确读取")
	}
	in.Devices = &pb.GrantAdminDeviceSet{}
	if err := saveGrantScope(ctx, tx, in); err != nil {
		t.Fatal("清空设备范围失败")
	}
	beforeScope := got
	got, err = readGrantScope(ctx, tx, "web", role)
	if err != nil || got.DeviceScope != "selected" || len(got.DeviceIds) != 0 {
		t.Fatal("空清单应拒绝全部设备")
	}
	delta := grantScopeDelta(beforeScope, got)
	if !slices.Equal(delta.RemovedIds, []int64{-9, 0, 5}) || len(delta.AddedIds) > 0 || !slices.Equal(delta.ChangedFields, []string{"deviceIds"}) {
		t.Fatal("设备撤权审计缺少实际清单差异")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_field(id,client,role_id,field_code,access_level)
 VALUES ($1,'web',$2,'legacy_readonly','read'),($3,'web',$2,'macno','read')`, newID(), role, newID()); err != nil {
		t.Fatal("合成旧规则失败")
	}
	fields := &pb.GrantAdminReplaceFieldsRequest{ActorId: in.ActorId, Client: "web", RoleId: role, Rules: &pb.GrantAdminFieldSet{Fields: []*pb.GrantAdminField{{Code: "name", AccessLevel: "write"}, {Code: "sn", AccessLevel: "read"}}}}
	if _, err := NewReplaceRoleFieldsLogic(ctx, deps).ReplaceRoleFields(fields); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("未授权字段写入应被拒绝，实际状态 %v", status.Code(err))
	}
	if err := saveGrantFields(ctx, tx, fields); err != nil {
		t.Fatal("字段替换失败")
	}
	rules, err := readGrantFields(ctx, tx, "web", role)
	if err != nil || len(rules.Fields) != 3 || rules.Fields[0].Code != "legacy_readonly" || rules.Fields[1].Code != "name" || rules.Fields[1].AccessLevel != "write" || rules.Fields[2].Code != "sn" {
		t.Fatal("字段替换未保留旧规则或可见级别错误")
	}
	fields.Rules = &pb.GrantAdminFieldSet{}
	if err := saveGrantFields(ctx, tx, fields); err != nil {
		t.Fatal("取消全部新规则失败")
	}
	beforeFields := rules
	rules, err = readGrantFields(ctx, tx, "web", role)
	if err != nil || len(rules.Fields) != 1 || rules.Fields[0].Code != "legacy_readonly" {
		t.Fatal("清空不应删除历史规则")
	}
	delta = grantFieldsDelta(beforeFields, rules)
	if !strings.Contains(delta.Summary, "name write → hidden") || !strings.Contains(delta.Summary, "sn read → hidden") || strings.Contains(delta.Summary, "legacy_readonly") {
		t.Fatal("字段审计应仅列出真实变化的受控字段及级别")
	}
}
