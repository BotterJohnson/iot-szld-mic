package logic

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// rhythmEndpoint 仅记录单机范围与发布版派生的协议内容。
type rhythmEndpoint struct {
	device.Device
	scope    *device.RhythmDeviceRequest
	calls    int
	sent     *device.RhythmDispatchRequest
	mismatch bool
}

// GetRhythmDevice 用空型号、无扩展能力模拟静态设备。
func (g *rhythmEndpoint) GetRhythmDevice(ctx context.Context, in *device.RhythmDeviceRequest, _ ...grpc.CallOption) (*device.RhythmDeviceProfile, error) {
	g.scope = in
	return &device.RhythmDeviceProfile{}, nil
}

// DispatchRhythmLevel 回显持久化任务号，可模拟无关设备回包。
func (g *rhythmEndpoint) DispatchRhythmLevel(ctx context.Context, in *device.RhythmDispatchRequest, _ ...grpc.CallOption) (*device.OpsCommand, error) {
	g.sent = in
	g.calls++
	id := in.RequestId
	if g.mismatch {
		id = "other"
	}
	return &device.OpsCommand{Id: 9, RequestId: id, Status: "queued"}, nil
}

// TestExecuteBoundary 范围缺失、设备主键缺失和请求号无效均不得下发。
func TestExecuteBoundary(t *testing.T) {
	ctx := t.Context()
	gateway := &rhythmEndpoint{}
	s := &svc.ServiceContext{Device: gateway}
	get, send := NewGetRhythmCatalogLogic(ctx, s), NewSendRhythmLevelLogic(ctx, s)
	var id int64
	grant := &pb.RhythmDeviceGrant{DeviceId: &id, ActorId: 1}
	if _, err := get.GetRhythmCatalog(&pb.RhythmCatalogQuery{Access: grant}); status.Code(err) != codes.PermissionDenied || gateway.scope != nil {
		t.Fatal("越权访问目录")
	}
	grant.Granted = true
	if _, err := send.SendRhythmLevel(&pb.RhythmSendRequest{Access: grant, VersionId: &id, LevelId: &id, RequestId: " "}); status.Code(err) != codes.InvalidArgument || gateway.scope != nil {
		t.Fatal("无效请求号")
	}
	if _, err := get.GetRhythmCatalog(&pb.RhythmCatalogQuery{Access: grant}); status.Code(err) != codes.Unavailable || gateway.scope.GetDeviceId() != 0 || gateway.scope.GetAccess().GetActorId() != 1 || len(gateway.scope.Access.Scopes) != 1 || gateway.scope.Access.Scopes[0].All || len(gateway.scope.Access.Scopes[0].DeviceIds) != 1 || gateway.scope.Access.Scopes[0].DeviceIds[0] != id {
		t.Fatal("范围扩大或缺库时放行")
	}
	grant.DeviceId = nil
	if _, err := get.GetRhythmCatalog(&pb.RhythmCatalogQuery{Access: grant}); status.Code(err) != codes.InvalidArgument || gateway.calls != 0 {
		t.Fatal("缺少设备主键")
	}
}

// TestExecuteSingleSegment 动态设备的单段档位仍需发送处方，校验编号、总时长和内容完全匹配。
func TestExecuteSingleSegment(t *testing.T) {
	level := &pb.RhythmLevelView{Id: 0, StaticRate: 7, TotalMinutes: 5, PrescriptionNo: 255, PayloadHex: "FF01012805", Segments: []*pb.RhythmSegment{{Position: 1, RateTenths: 40, DurationMinutes: 5}}}
	item, err := catalogLevel(level, "09CA")
	if err != nil || item.StaticRate != 0 || item.PrescriptionNo != 255 || item.PayloadHex != "FF01012805" {
		t.Fatal("单段应按动态处方下发")
	}
	level.PayloadHex = "FF01013205"
	if _, err := catalogLevel(level, "09CA"); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("下发与分段不符的数据区")
	}
	level.PayloadHex = "FE01012805"
	level.PrescriptionNo = 254
	if _, err := catalogLevel(level, "09CA"); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("编号未匹配档位")
	}
	level.Id = -1
	if _, err := catalogLevel(level, "09CA"); err != nil {
		t.Fatal("历史负主键被错误拒绝")
	}
	level.TotalMinutes = 2
	if _, err := catalogLevel(level, "09C6"); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("静态时长必须来自分段")
	}
}
