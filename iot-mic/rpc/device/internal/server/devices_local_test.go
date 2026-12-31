//go:build integration

package server

import (
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalDeviceQueries 在回滚事务中验证逐设备权限、编号检索、分页和真实快照字段。
func TestLocalDeviceQueries(t *testing.T) {
	tx := deviceTestTx(t)
	ctx := t.Context()
	first := -idgen.Device()
	second, hidden := first+1, first+2
	key := "00" + rand.Text()
	if _, err := tx.ExecContext(ctx, `INSERT INTO device.device(id,device_no,sn,name) VALUES
        ($1,'secret-number'||$4,$4||'SN','甲设备'),
        ($2,$4||'B',NULL,'仅名称命中'),
        ($3,$4||'C',$4||'SN3','范围外')`, first, second, hidden, key); err != nil {
		t.Fatal("创建合成设备失败")
	}
	heartbeat := time.Unix(1_750_000_000, 750_000_000)
	if _, err := tx.ExecContext(ctx, `INSERT INTO device.device_state(id,device_id,last_heartbeat_at,last_reported_at,firmware_version)
        VALUES ($1,$2,$3,$4,'001.02')`, -idgen.Device(), first, heartbeat, heartbeat.Add(time.Hour)); err != nil {
		t.Fatal("创建合成设备快照失败")
	}
	service := NewDeviceServer(&svc.ServiceContext{Devices: model.GrantDevices{DB: tx}})
	scopes := []*pb.GrantDeviceScope{
		{DeviceIds: []int64{first}, ReadableFields: []string{"sn", "last_heartbeat_at"}},
		{DeviceIds: []int64{first}, ReadableFields: []string{"name"}},
		{DeviceIds: []int64{second}, ReadableFields: []string{"name", "macno", "version", "last_heartbeat_at"}},
	}
	req := &pb.ListDevicesRequest{Scopes: scopes, Keyword: "  " + strings.ToLower(key) + "  ", Page: 1, PageSize: 1}
	page, err := service.ListDevices(ctx, req)
	if err != nil || page.GetTotal() != 2 || len(page.GetItems()) != 1 || page.Items[0].Id != first ||
		page.Items[0].GetSn() != key+"SN" || page.Items[0].DeviceNo != nil || page.Items[0].GetName() != "甲设备" {
		t.Fatal("首台设备仅可读 SN 与名称，重叠授权只计一次")
	}
	req.Page = 2
	page, err = service.ListDevices(ctx, req)
	if err != nil || page.GetTotal() != 2 || len(page.GetItems()) != 1 || page.Items[0].Id != second ||
		page.Items[0].GetDeviceNo() != key+"B" || page.Items[0].Sn != nil {
		t.Fatal("第二台设备应按通信编号命中")
	}
	req.Page = 3
	if page, err = service.ListDevices(ctx, req); err != nil || page.GetTotal() != 2 || len(page.GetItems()) != 0 {
		t.Fatal("空页仍应返回授权总数")
	}
	req.Page = 1
	for _, word := range []string{"仅名称命中", "secret-number", "%", "_"} {
		req.Keyword = word
		if page, err = service.ListDevices(ctx, req); err != nil || page.GetTotal() != 0 || len(page.GetItems()) != 0 {
			t.Fatal("设备列表不得按名称、隐藏编号或通配符检索")
		}
	}

	detail, err := service.GetDevice(ctx, &pb.GetDeviceRequest{Id: first, Scopes: scopes})
	if err != nil || detail.GetId() != first || detail.DeviceNo != nil || detail.GetSn() != key+"SN" ||
		detail.GetName() != "甲设备" || !detail.CanReadHeartbeat || detail.GetLastHeartbeatAt() != heartbeat.Unix() ||
		detail.CanReadFirmware || detail.FirmwareVersion != nil {
		t.Fatal("应读取有效心跳的 Unix 秒并隐藏范围外角色的固件字段")
	}
	detail, err = service.GetDevice(ctx, &pb.GetDeviceRequest{Id: second, Scopes: scopes})
	if err != nil || detail.GetId() != second || !detail.CanReadHeartbeat || !detail.CanReadFirmware ||
		detail.LastHeartbeatAt != nil || detail.FirmwareVersion != nil {
		t.Fatal("允许查看但从未上报的设备应保留空快照")
	}
	all := []*pb.GrantDeviceScope{{All: true, ReadableFields: []string{"version"}}}
	detail, err = service.GetDevice(ctx, &pb.GetDeviceRequest{Id: first, Scopes: all})
	if err != nil || !detail.GetCanReadFirmware() || detail.GetFirmwareVersion() != "001.02" ||
		detail.LastHeartbeatAt != nil || detail.CanReadHeartbeat || detail.Sn != nil || detail.Name != nil {
		t.Fatal("仅上报版本可读时应保留前导零并隐藏其他字段")
	}
	for _, check := range []*pb.GetDeviceRequest{
		{Id: hidden, Scopes: scopes}, {Id: first}, {Id: hidden + 1, Scopes: all},
	} {
		if result, err := service.GetDevice(ctx, check); status.Code(err) != codes.NotFound || result != nil {
			t.Fatal("越权、撤权和不存在均应返回相同的无资料结果")
		}
	}
}
