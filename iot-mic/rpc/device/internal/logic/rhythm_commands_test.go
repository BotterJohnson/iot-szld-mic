package logic

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRhythmCommands 在访问下游前拒绝无权限、范围外或协议数据不完整的请求。
func TestRhythmCommands(t *testing.T) {
	ctx := t.Context()
	s := &svc.ServiceContext{}
	get := NewGetRhythmDeviceLogic(ctx, s)
	dispatch := NewDispatchRhythmLevelLogic(ctx, s)
	t.Setenv("IOT_DEVICE_COMMAND_URL", "")
	a := &pb.DeviceAccess{ActorId: 1}
	id, version, level := int64(0), int64(-1), int64(255)
	q := &pb.RhythmDeviceRequest{DeviceId: &id, Access: a}
	d := &pb.RhythmDispatchRequest{DeviceId: &id, Access: a, VersionId: &version, LevelId: &level, RequestId: "r1", Protocol: "09CA", TotalMinutes: 5, PrescriptionNo: 255, PayloadHex: "FF010228033202"}
	if _, err := get.GetRhythmDevice(q); status.Code(err) != codes.NotFound {
		t.Fatal("越权读取设备未拦截")
	}
	// 仅通过实际 RPC 的错误分类判断是否越过参数与权限校验。
	check := func(want codes.Code) {
		t.Helper()
		if _, err := dispatch.DispatchRhythmLevel(d); status.Code(err) != want {
			t.Fatalf("下发预期 %v，实际 %v", want, status.Code(err))
		}
	}
	check(codes.NotFound)
	a.Scopes = []*pb.GrantDeviceScope{{DeviceIds: []int64{0}}}
	if _, err := get.GetRhythmDevice(q); status.Code(err) != codes.Unavailable {
		t.Fatal("授权的历史主键应进入设备查询")
	}
	a.ActorId = 0
	if _, err := get.GetRhythmDevice(q); status.Code(err) != codes.PermissionDenied {
		t.Fatal("未识别主体仍能读取设备")
	}
	check(codes.PermissionDenied)
	a.ActorId = 1
	check(codes.Unavailable)
	d.RequestId = strings.Repeat("x", 101)
	check(codes.InvalidArgument)
	d.RequestId = "ok"
	d.VersionId = nil
	check(codes.InvalidArgument)
	d.VersionId = &version
	d.StaticRate = 40
	check(codes.InvalidArgument)
	d.StaticRate = 0
	for _, payload := range []string{"", "FF01012", "FF01012Z05", "ff01012805", "FE01012805", "FF02012805", "FF01022805", "FF0101FF05", "FF01010905", "FF01012800", "FF01012806", "FF0141" + strings.Repeat("2801", 65)} {
		d.PayloadHex = payload
		check(codes.InvalidArgument)
	}
	d.PayloadHex = "FF01012805"
	d.PrescriptionNo = 254
	check(codes.InvalidArgument)
	d.PrescriptionNo = 255
	d.Protocol = "09C6"
	d.StaticRate = 40
	check(codes.InvalidArgument)
	d.PrescriptionNo = 0
	d.PayloadHex = ""
	check(codes.Unavailable)
	d.StaticRate = 0
	check(codes.InvalidArgument)
	d.Protocol = "09CB"
	check(codes.InvalidArgument)
}

// TestRhythmGateway 模拟受信通信网关，设备号、请求号、应答码和处方编号均须对应。
func TestRhythmGateway(t *testing.T) {
	// 每个请求单独匹配一个证据，调用计数同时验证超时不重发。
	for _, tc := range []struct {
		protocol, body string
		valid          bool
	}{
		{"09CA", `"deviceNo":"0007","ackCode":"09CB","prescriptionNo":255`, true},
		{"09CA", `"deviceNo":"0008","ackCode":"09CB","prescriptionNo":255`, false},
		{"09CA", `"ackCode":"09CB","prescriptionNo":255`, false},
		{"09CA", `"deviceNo":"0007","ackCode":"09CA","prescriptionNo":255`, false},
		{"09CA", `"deviceNo":"0007","ackCode":"09CB","prescriptionNo":254`, false},
		{"09CA", `"deviceNo":"0007","ackCode":"09CB"`, false},
		{"09C6", `"deviceNo":"0007","ackCode":"09C6"`, true},
		{"09C6", `"deviceNo":"0007","ackCode":"09CB","prescriptionNo":255`, false},
		{"09C6", `"deviceNo":"0007","ackCode":"09C6","prescriptionNo":0`, false},
		{"09CA", "timeout", false},
	} {
		calls := 0
		// 只核对本次提交的数据区，测试不连接外部设备。
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["command"] != "rhythm" || body["protocol"] != tc.protocol || body["totalMinutes"] != float64(5) {
				t.Error("网关指令参数错误")
			}
			if tc.protocol == "09C6" {
				if body["staticRate"] != float64(40) || body["payloadHex"] != nil || body["prescriptionNo"] != nil {
					t.Error("静态下发夹带动态数据")
				}
			} else if body["staticRate"] != nil || body["prescriptionNo"] != float64(255) || body["payloadHex"] != "FF01012805" {
				t.Error("动态数据区错误")
			}
			if tc.body == "timeout" {
				w.WriteHeader(http.StatusGatewayTimeout)
				return
			}
			_, _ = w.Write([]byte(`{"requestId":"r1","status":"ack","sentAtMs":1000,"ackAtMs":1010,` + tc.body + `}`))
		}))
		in := &pb.RhythmDispatchRequest{RequestId: "r1", Protocol: tc.protocol, TotalMinutes: 5}
		if in.Protocol == "09C6" {
			in.StaticRate = 40
		} else {
			in.PrescriptionNo = 255
			in.PayloadHex = "FF01012805"
		}
		g := opsGateway{endpoint: server.URL, token: "测试"}
		reply, err := g.submit(t.Context(), rhythmEnvelope("0007", in))
		server.Close()
		if calls != 1 || (err == nil) != tc.valid || tc.valid && reply.GetStatus() != "ack" || tc.body == "timeout" && status.Code(err) != codes.DeadlineExceeded {
			t.Fatalf("同步证据分类错误 %q %v", tc.body, err)
		}
	}
}
