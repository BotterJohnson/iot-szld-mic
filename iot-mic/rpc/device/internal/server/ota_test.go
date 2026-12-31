package server

import (
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// TestOtaBoundary 校验内网事件与外部业务动作分别鉴权。
func TestOtaBoundary(t *testing.T) {
	s := NewDeviceServer(&svc.ServiceContext{})
	ctx := t.Context()
	if _, err := s.ClaimOtaTransfer(ctx, &pb.OtaClaim{}); status.Code(err) != codes.Unauthenticated {
		t.Fatal("禁止未认证的升级领取")
	}
	if _, err := s.ReportOtaProgress(ctx, &pb.OtaProgress{}); status.Code(err) != codes.Unauthenticated {
		t.Fatal("禁止未认证的传输回执")
	}
	if _, err := s.PreviewOta(ctx, &pb.OtaPreview{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("缺少授权不应预览")
	}
	if _, err := s.GetOtaSetting(ctx, &pb.OtaDevice{Access: &pb.DeviceAccess{ActorId: 1}, Id: 9}); status.Code(err) != codes.NotFound {
		t.Fatal("越权不应泄露设备状态")
	}
}
