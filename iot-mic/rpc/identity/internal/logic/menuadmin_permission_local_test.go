package logic

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalPermissionAdmin 在回滚事务中核对编码、启停、跨端隔离和既有角色授权上限。
func TestLocalPermissionAdmin(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_PERMISSION_TEST") != "1" {
		t.Skip("仅显式启用时连接本机开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启开发库事务")
	}
	// 无论断言成功与否都撤销合成数据。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("动作字典测试回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}
	actor, id, role := newID(), newID(), newID()
	resource := "test_" + strings.ToLower(rand.Text())
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user(id,client,username,display_name,enabled,password_hash) VALUES ($1,'web',$2,'测试操作者',true,'test-only')`, actor, rand.Text()); err != nil {
		t.Fatal("无法创建合成操作者")
	}
	limited := newID()
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,enabled) VALUES ($1,'web',$2,'受限角色',true)`, limited, rand.Text()); err != nil {
		t.Fatal("受限角色创建失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES ($1,'web',$2,$3)`, newID(), actor, limited); err != nil {
		t.Fatal("绑定受限角色失败")
	}
	request := &pb.MenuAdminCreatePermissionRequest{ActorId: actor, Client: "web", Resource: resource, Action: "read", Name: "读取"}
	if err := insertPermission(ctx, tx, id, request); err != nil {
		t.Fatal("动作创建失败")
	}
	// 通过列表接口对应的查询检查展示结果和编码稳定性。
	check := func(name string, enabled bool) {
		t.Helper()
		items, err := listPermissionItems(ctx, tx, "web")
		if err != nil {
			t.Fatal("动作查询失败")
		}
		for _, item := range items {
			if item.Id == id {
				if item.Client != "web" || item.Code != resource+".read" || item.Name != name || item.Enabled != enabled {
					t.Fatal("动作编码、名称或状态不匹配")
				}
				return
			}
		}
		t.Fatal("遗漏本次创建的动作")
	}
	check("读取", false)
	if _, err := renamePermission(ctx, tx, &pb.MenuAdminUpdatePermissionRequest{ActorId: actor, Client: "web", Id: id, Name: "查看"}); err != nil {
		t.Fatal("修改动作名称失败")
	}
	if _, err := changePermissionStatus(ctx, tx, actor, "web", id, true); err != nil {
		t.Fatal("启用未绑定动作失败")
	}
	check("查看", true)
	if change, err := changePermissionStatus(ctx, tx, actor, "web", id, true); err != nil || change.GetSummary() != "无变更" || len(change.GetChangedFields()) != 0 {
		t.Fatal("重复启用不应产生虚假变更")
	}
	if _, err := changePermissionStatus(ctx, tx, actor, "mini", id, false); err == nil {
		t.Fatal("跨端停用应拒绝")
	}
	if _, err := changePermissionStatus(ctx, tx, actor, "web", id, false); err != nil {
		t.Fatal("显式停用失败")
	}
	check("查看", false)
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,device_scope,enabled) VALUES ($1,'web',$2,'高权限角色','all',false)`, role, rand.Text()); err != nil {
		t.Fatal("高权限角色创建失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id) VALUES ($1,'web',$2,$3)`, newID(), role, id); err != nil {
		t.Fatal("绑定动作失败")
	}
	if _, err := changePermissionStatus(ctx, tx, actor, "web", id, true); status.Code(err) != codes.PermissionDenied {
		t.Fatal("禁止借高权限角色引用恢复越权动作")
	}
	check("查看", false)
}
