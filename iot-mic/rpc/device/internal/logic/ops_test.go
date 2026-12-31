package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// TestOpsCleanupLoop 按模拟时钟验证首次触发、每轮期限和取消后的退出。
func TestOpsCleanupLoop(t *testing.T) {
	// 隔离定时器，整个测试不连接数据库也无需真实等待。
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		calls := 0
		// 每次只接受上限明确且受五秒期限保护的清理调用。
		go sampleCleanupLoop(ctx, func(batch context.Context, limit int32) error {
			calls++
			deadline, ok := batch.Deadline()
			if !ok || time.Until(deadline) != 5*time.Second || limit != 10000 {
				t.Error("清理批次没有期限或超出行数限制")
			}
			return nil
		})
		synctest.Wait()
		if calls != 0 {
			t.Fatal("启动时不应立即清理")
		}
		time.Sleep(2*time.Minute + time.Second)
		synctest.Wait()
		if calls != 2 {
			t.Fatalf("清理次数错误 %d", calls)
		}
		cancel()
		time.Sleep(time.Minute)
		synctest.Wait()
		if calls != 2 {
			t.Fatal("取消后不得继续触发清理")
		}
	})
}

// TestOpsAccess 可信报告需要独立内网凭据，管理端按本次设备和字段范围拒绝越权。
func TestOpsAccess(t *testing.T) {
	ctx := t.Context()
	sc := &svc.ServiceContext{}
	t.Setenv("IOT_DEVICE_GATEWAY_TOKEN", "SECRET_TOKEN")
	// 只核对固定状态，不允许回显网关凭证、设备号或错误描述。
	check := func(err error, want codes.Code) {
		t.Helper()
		if status.Code(err) != want || strings.Contains(err.Error(), "SECRET") {
			t.Fatalf("预期 %s，实际 %s", want, status.Code(err))
		}
	}
	event := &pb.OpsHeartbeatEvent{DeviceNo: "SECRET_NO", ReceivedAtMs: time.Now().UnixMilli(), HardwareCode: "NOPE"}
	_, err := NewRecordDeviceHeartbeatLogic(ctx, sc).RecordDeviceHeartbeat(event)
	check(err, codes.PermissionDenied)
	ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("x-device-gateway-token", "SECRET_TOKEN"))
	_, err = NewRecordDeviceHeartbeatLogic(ctx, sc).RecordDeviceHeartbeat(event)
	check(err, codes.InvalidArgument)
	_, err = NewRecordDeviceStateLogic(ctx, sc).RecordDeviceState(&pb.OpsStateEvent{DeviceNo: "SECRET_NO", ReceivedAtMs: event.ReceivedAtMs, State: &pb.OpsRunState{UsageState: "using"}})
	check(err, codes.InvalidArgument)
	_, err = NewRecordCommandReceiptLogic(ctx, sc).RecordCommandReceipt(&pb.OpsReceipt{DeviceNo: "SECRET_NO", RequestId: "R1", Status: "ack"})
	check(err, codes.InvalidArgument)
	_, err = NewExpireDeviceSamplesLogic(ctx, sc).ExpireDeviceSamples(&pb.OpsCleanupRequest{Limit: 0})
	check(err, codes.InvalidArgument)
	a := &pb.DeviceAccess{ActorId: 88, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{-7}}}}
	_, err = NewGetDeviceSnapshotLogic(ctx, sc).GetDeviceSnapshot(&pb.OpsDeviceRequest{Access: a, DeviceId: 0})
	check(err, codes.NotFound)
	_, err = NewGetDeviceTimelineLogic(ctx, sc).GetDeviceTimeline(&pb.OpsWindowRequest{Access: a, DeviceId: -7, FromMs: 1000, ToMs: 1200})
	check(err, codes.PermissionDenied)
	_, err = NewGetDeviceUsageLogic(ctx, sc).GetDeviceUsage(&pb.OpsListRequest{Access: a, DeviceId: -7, Page: 1, PageSize: 10})
	check(err, codes.PermissionDenied)
	_, err = NewReportDeviceFaultLogic(ctx, sc).ReportDeviceFault(&pb.OpsReportRequest{Access: a, DeviceId: -7, Description: "故障", FileIds: []int64{3, 3}})
	check(err, codes.InvalidArgument)
	_, err = NewCloseDeviceFaultLogic(ctx, sc).CloseDeviceFault(&pb.OpsCloseRequest{Access: a, DeviceId: -7, Resolution: " "})
	check(err, codes.InvalidArgument)
	_, err = NewApplyDeviceModeLogic(ctx, sc).ApplyDeviceMode(&pb.OpsModeRequest{Access: a, DeviceId: -7, RequestId: "k1"})
	check(err, codes.InvalidArgument)
}

// TestOpsGateway 以本机隔离网关核对请求号、凭据、实际发送证据和禁止跟随重定向。
func TestOpsGateway(t *testing.T) {
	t.Setenv("IOT_DEVICE_GATEWAY_TOKEN", "SECRET_TOKEN")
	t.Setenv("IOT_DEVICE_COMMAND_URL", "")
	if _, err := commandGateway(); err == nil {
		t.Fatal("无配置时不能派发")
	}
	var calls int
	// 模拟首包返回发送凭证，第二包重定向诱发二次请求。
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var payload commandEnvelope
		if r.Method != "POST" || r.Header.Get("X-Device-Gateway-Token") != "SECRET_TOKEN" || json.NewDecoder(r.Body).Decode(&payload) != nil || payload.RequestID != "req-1" || payload.DeviceNo != "0007" || payload.Command != "mode" || payload.ModeValue == nil || *payload.ModeValue != 0 {
			t.Error("请求体或追踪身份有误")
		}
		if calls > 1 {
			w.Header().Set("Location", "/unexpected")
			w.WriteHeader(http.StatusTemporaryRedirect)
			return
		}
		_, _ = w.Write([]byte(`{"requestId":"req-1","status":"sent","sentAtMs":1500}`))
	}))
	defer server.Close()
	t.Setenv("IOT_DEVICE_COMMAND_URL", server.URL)
	gateway, err := commandGateway()
	if err != nil {
		t.Fatal("连接测试网关失败")
	}
	value := int32(0)
	req := commandEnvelope{DeviceNo: "0007", RequestID: "req-1", Command: "mode", ModeValue: &value}
	receipt, err := gateway.submit(t.Context(), req)
	if err != nil || receipt.GetSentAtMs() != 1500 || receipt.AckAtMs != nil {
		t.Fatal("分派成功不能视为应答")
	}
	if _, err = gateway.submit(t.Context(), req); err == nil || calls != 2 {
		t.Fatal("未知结果时不能重定向或重发")
	}
	expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	if _, err = gateway.submit(expired, req); status.Code(err) != codes.DeadlineExceeded || calls != 2 {
		t.Fatal("已超时的调用必须保留超时分类且停止发送")
	}
}

// TestOpsTimePolicy 网关同一毫秒可提交有序事件，保留和采样周期显式可配置。
func TestOpsTimePolicy(t *testing.T) {
	t.Setenv("IOT_HEARTBEAT_SAMPLE_SECONDS", "")
	t.Setenv("IOT_HEARTBEAT_RETENTION_DAYS", "")
	interval, retention, err := samplePolicy()
	if err != nil || interval != 5*time.Minute || retention != 30*24*time.Hour {
		t.Fatal("采样默认配置错误")
	}
	t.Setenv("IOT_HEARTBEAT_SAMPLE_SECONDS", "60")
	t.Setenv("IOT_HEARTBEAT_RETENTION_DAYS", "2")
	interval, retention, err = samplePolicy()
	if err != nil || interval != time.Minute || retention != 48*time.Hour {
		t.Fatal("采样配置覆盖无效")
	}
	t.Setenv("IOT_HEARTBEAT_RETENTION_DAYS", "-1")
	if _, _, err = samplePolicy(); err == nil {
		t.Fatal("保留期非法时须拒绝")
	}
	first, ok := opsTime(1000, 0)
	second, ok2 := opsTime(1000, 2)
	if !ok || !ok2 || second.Sub(first) != 2*time.Microsecond {
		t.Fatal("同毫秒顺序丢失")
	}
	if _, ok = opsTime(1000, 1000); ok {
		t.Fatal("同毫秒顺序越界")
	}
}
