//go:build integration

package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// deviceTestTx 仅在 V2 开发库建立独立测试事务，任何退出路径均回滚。
func deviceTestTx(t *testing.T) *sql.Tx {
	t.Helper()
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("设备授权开发库配置不可用")
	}
	// 事务回滚后释放测试连接池。
	t.Cleanup(func() { db.Close() })
	ctx := t.Context()
	// 测试上下文在执行 Cleanup 前即取消，事务的回滚由下方清理函数负责。
	tx, err := db.BeginTx(context.WithoutCancel(ctx), nil)
	if err != nil {
		t.Fatal("无法启动设备授权测试事务")
	}
	// 无论用例是否中断都撤销本次样本，并检查回滚结果。
	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil {
			t.Error("设备授权测试事务未正常回滚")
		}
	})
	var database string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("未连接预期开发库")
	}
	return tx
}

// TestLocalGrantDevices 在开发库独立事务内验证设备范围、字段过滤和批量校验，不保留样本。
func TestLocalGrantDevices(t *testing.T) {
	ctx := t.Context()
	tx := deviceTestTx(t)
	first := -idgen.Device()
	second, third := first+1, first+2
	key := "00" + rand.Text()
	if _, err := tx.ExecContext(ctx, `INSERT INTO device.device(id,device_no,sn,name,status) VALUES
		($1,$4||'a',$4||'SN','不可搜索','inactive'),
		($2,$4||'b',NULL,$4||'B','disabled'),
		($3,$4||'c',$4||'SN3','不可见','enabled')`, first, second, third, key); err != nil {
		t.Fatal("无法建立设备授权合成样本")
	}
	service := NewDeviceServer(&svc.ServiceContext{Devices: model.GrantDevices{DB: tx}})
	targets := &pb.ValidateGrantTargetsRequest{DeviceIds: []int64{first, second, third}}
	if reply, err := service.ValidateGrantTargets(ctx, targets); err != nil || !reply.GetValid() {
		t.Fatal("三种在档状态都应允许选择")
	}
	targets.DeviceIds = append(targets.DeviceIds, first+3)
	if reply, err := service.ValidateGrantTargets(ctx, targets); err != nil || reply.GetValid() {
		t.Fatal("部分设备不存在时整批无效")
	}
	req := &pb.SearchGrantDevicesRequest{Page: 1, PageSize: 1, Keyword: strings.ToLower(key), Scopes: []*pb.GrantDeviceScope{
		{DeviceIds: []int64{first}, ReadableFields: []string{"sn"}},
		{DeviceIds: []int64{first}, ReadableFields: []string{"macno"}},
		{DeviceIds: []int64{second}, ReadableFields: []string{"name"}},
	}}
	page, err := service.SearchGrantDevices(ctx, req)
	if err != nil || page.GetTotal() != 2 || len(page.GetItems()) != 1 {
		t.Fatal("授权范围必须在搜索、计数和分页前应用，交集设备只计一次")
	}
	if item := page.Items[0]; item.Id != first || item.GetSn() != key+"SN" || item.GetDeviceNo() != key+"a" || item.Name != nil {
		t.Fatal("首台设备只应合并覆盖本机的可读字段并保留前导零")
	}
	req.Page = 2
	page, err = service.SearchGrantDevices(ctx, req)
	if err != nil || page.GetTotal() != 2 || len(page.GetItems()) != 1 || page.Items[0].Id != second ||
		page.Items[0].DeviceNo != nil || page.Items[0].Sn != nil || page.Items[0].GetName() != key+"B" {
		t.Fatal("次页设备不应继承上一台的编号权限")
	}
	req.Page = 3
	if page, err = service.SearchGrantDevices(ctx, req); err != nil || page.GetTotal() != 2 || len(page.GetItems()) != 0 {
		t.Fatal("越过末页仍须返回授权总数")
	}
	req.Page = 1
	for _, keyword := range []string{"不可搜索", "%", "_", key + "a_"} {
		req.Keyword = keyword
		if page, err = service.SearchGrantDevices(ctx, req); err != nil || page.GetTotal() != 0 {
			t.Fatal("不得通过隐藏字段或通配符检索设备")
		}
	}
	req.Scopes = []*pb.GrantDeviceScope{{All: true, ReadableFields: []string{"device_no"}}}
	req.Keyword, req.PageSize = key, 10
	if page, err = service.SearchGrantDevices(ctx, req); err != nil || page.GetTotal() != 3 || len(page.GetItems()) != 3 {
		t.Fatal("显式全部范围应找到全部合成样本")
	}
}
