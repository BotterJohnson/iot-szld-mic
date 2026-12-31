package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// opsDeviceStub 只替换实际设备客户端，用合成数据核对每条路由的权限、入参和结果。
type opsDeviceStub struct {
	device.Device
	called, version, key string
	calls                int
	access               *device.DeviceAccess
	id                   int64
	mode                 *int32
	files                []int64
	err                  error
}

// GetDeviceSnapshot 模拟读取设备运行快照。
func (x *opsDeviceStub) GetDeviceSnapshot(_ context.Context, r *device.OpsDeviceRequest, _ ...grpc.CallOption) (*device.OpsSnapshot, error) {
	x.called = "GetDeviceSnapshot"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsSnapshot{Reported: true, FirmwareVersion: &x.version}, x.err
}

// GetDeviceTimeline 模拟查询采样心跳和在线区间。
func (x *opsDeviceStub) GetDeviceTimeline(_ context.Context, r *device.OpsWindowRequest, _ ...grpc.CallOption) (*device.OpsTimeline, error) {
	x.called = "GetDeviceTimeline"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsTimeline{Periods: []*device.OpsPeriod{{State: "unknown", FromMs: 10, ToMs: 20}}}, x.err
}

// GetDeviceUsage 模拟汇总并分页查询使用时段。
func (x *opsDeviceStub) GetDeviceUsage(_ context.Context, r *device.OpsListRequest, _ ...grpc.CallOption) (*device.OpsUsage, error) {
	x.called = "GetDeviceUsage"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsUsage{Total: 2, Unresolved: 2}, x.err
}

// StartDeviceRun 模拟提交启动指令。
func (x *opsDeviceStub) StartDeviceRun(_ context.Context, r *device.OpsRunRequest, _ ...grpc.CallOption) (*device.OpsCommand, error) {
	x.called = "StartDeviceRun"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsCommand{Id: 99, RequestId: r.RequestId, Status: "queued"}, x.err
}

// StopDeviceRun 模拟提交停止指令。
func (x *opsDeviceStub) StopDeviceRun(_ context.Context, r *device.OpsRunRequest, _ ...grpc.CallOption) (*device.OpsCommand, error) {
	x.called = "StopDeviceRun"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsCommand{Id: 99, RequestId: r.RequestId, Status: "queued"}, x.err
}

// ApplyDeviceMode 模拟提交模式切换指令。
func (x *opsDeviceStub) ApplyDeviceMode(_ context.Context, r *device.OpsModeRequest, _ ...grpc.CallOption) (*device.OpsCommand, error) {
	x.called = "ApplyDeviceMode"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++
	x.mode = r.ModeValue
	return &device.OpsCommand{Id: 99, RequestId: r.RequestId, Status: "queued"}, x.err
}

// ListDeviceCommands 模拟按请求号回查或分页查询通信记录。
func (x *opsDeviceStub) ListDeviceCommands(_ context.Context, r *device.OpsCommandsRequest, _ ...grpc.CallOption) (*device.OpsCommandList, error) {
	x.called = "ListDeviceCommands"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++
	x.key = r.RequestId
	return &device.OpsCommandList{Total: 0}, x.err
}

// ListDeviceFaults 模拟分页查询人工故障反馈。
func (x *opsDeviceStub) ListDeviceFaults(_ context.Context, r *device.OpsListRequest, _ ...grpc.CallOption) (*device.OpsFaultList, error) {
	x.called = "ListDeviceFaults"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsFaultList{Total: 0}, x.err
}

// GetDeviceFault 模拟读取故障详情、附件编号和维修时间线。
func (x *opsDeviceStub) GetDeviceFault(_ context.Context, r *device.OpsFaultRequest, _ ...grpc.CallOption) (*device.OpsFaultDetail, error) {
	x.called = "GetDeviceFault"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsFaultDetail{Fault: &device.OpsFault{Id: r.FaultId}, FileIds: []int64{9007199254740993}}, x.err
}

// ReportDeviceFault 模拟登记人工故障和已核验的私有图片。
func (x *opsDeviceStub) ReportDeviceFault(_ context.Context, r *device.OpsReportRequest, _ ...grpc.CallOption) (*device.OpsResult, error) {
	x.called = "ReportDeviceFault"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++
	x.files = r.FileIds
	return &device.OpsResult{Id: 77}, x.err
}

// AddDeviceRepair 模拟追加故障维修记录。
func (x *opsDeviceStub) AddDeviceRepair(_ context.Context, r *device.OpsRepairRequest, _ ...grpc.CallOption) (*device.OpsResult, error) {
	x.called = "AddDeviceRepair"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsResult{Id: 77}, x.err
}

// CloseDeviceFault 模拟登记最终结果并关闭故障单。
func (x *opsDeviceStub) CloseDeviceFault(_ context.Context, r *device.OpsCloseRequest, _ ...grpc.CallOption) (*device.OpsResult, error) {
	x.called = "CloseDeviceFault"
	x.access = r.Access
	x.id = r.DeviceId
	x.calls++

	return &device.OpsResult{Id: 77}, x.err
}

// TestDeviceOperationsRoutes 正式网关保留逐次权限、受信目标和审计，禁止未知结果时重发。
func TestDeviceOperationsRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 9, RoleIds: []int64{3}, ActionScopes: []*identity.GrantScope{{DeviceIds: []int64{-7}, ReadableFields: []string{"firmware_version"}}}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	audits := &auditStub{}
	d := &opsDeviceStub{version: "0019"}
	// 使用隔离的服务客户端构造完整 HTTP 路由。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Device: d, Platform: audits}
	}))
	logs := captureLogs(t)
	// 每次验明状态码、追踪与错误脱敏。
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := adminRequest(app, method, "/api/v1/devices/-7/"+path, body)
		var out status.Response[json.RawMessage]
		if w.Code != want || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.TraceID == "" || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("%s 预期 %d，实际 %d 或返回格式异常", path, want, w.Code)
		}
		return string(out.Data)
	}
	for _, tc := range []struct{ action, path, body, method, expect string }{
		{"device_telemetry.read", "snapshot", "", "GetDeviceSnapshot", `"firmwareVersion":"0019"`},
		{"device_telemetry.read", "timeline?fromMs=10&toMs=20", "", "GetDeviceTimeline", `"state":"unknown"`},
		{"device_telemetry.read", "usage", "", "GetDeviceUsage", `"items":[]`},
		{"device_command.send", "commands/start", `{"requestId":"r-start"}`, "StartDeviceRun", `"status":"queued"`},
		{"device_command.send", "commands/stop", `{"requestId":"r-stop"}`, "StopDeviceRun", `"id":"99"`},
		{"device_command.send", "commands/mode", `{"requestId":"r-mode","modeValue":0}`, "ApplyDeviceMode", `"requestId":"r-mode"`},
		{"device_command.read", "commands?requestId=r-mode", "", "ListDeviceCommands", `"items":[]`},
		{"device_fault.read", "faults", "", "ListDeviceFaults", `"items":[]`},
		{"device_fault.read", "faults/77", "", "GetDeviceFault", `"fileIds":["9007199254740993"]`},
		{"device_fault.report", "faults", `{"description":"故障","fileIds":["9007199254740993"]}`, "ReportDeviceFault", `"id":"77"`},
		{"device_fault.repair", "faults/77/repairs", `{"detail":"处理中"}`, "AddDeviceRepair", `"id":"77"`},
		{"device_fault.repair", "faults/77/close", `{"resolution":"完成"}`, "CloseDeviceFault", `"id":"77"`},
	} {
		method := "GET"
		if tc.body != "" {
			method = "POST"
		}
		p.Permissions = []string{tc.action}
		before := d.calls
		data := call(method, tc.path, tc.body, 200)
		if d.called != tc.method || d.calls != before+1 || !strings.Contains(data, tc.expect) || d.id != -7 || d.access.GetActorId() != 9 || len(d.access.Scopes) != 1 || !slices.Equal(d.access.Scopes[0].DeviceIds, []int64{-7}) {
			t.Fatalf("%s 授权传递或响应错误", tc.path)
		}
	}
	if d.mode == nil || *d.mode != 0 || d.key != "r-mode" || !slices.Equal(d.files, []int64{9007199254740993}) || len(audits.records) != 6 {
		t.Fatal("未保留协议零值、文件主键或操作审计")
	}
	before := d.calls
	p.Permissions = []string{"device_command.send"}
	call("POST", "commands/mode", `{"requestId":"r"}`, 400)
	call("POST", "commands/start", `{"requestId":"r","actorId":2}`, 400)
	call("GET", "commands", "", 403)
	call("GET", "snapshot", "", 403)
	if d.calls != before {
		t.Fatal("非法请求不应触发分派")
	}
	d.err = grpcstatus.Error(codes.DeadlineExceeded, "SECRET_COMMAND")
	call("POST", "commands/start", `{"requestId":"SECRET_ID"}`, 504)
	if d.calls != before+1 || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("超时被重试或日志泄露用户输入")
	}
}
