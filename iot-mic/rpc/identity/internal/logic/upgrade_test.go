package logic

import (
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// TestUpgradeGrantFailClosed 放行人缺失或授权库不可用时禁止执行。
func TestUpgradeGrantFailClosed(t *testing.T) {
	l := NewCheckUpgradeGrantLogic(t.Context(), &svc.ServiceContext{})
	if _, err := l.CheckUpgradeGrant(&pb.CheckUpgradeGrantRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("必须有放行人")
	}
	if _, err := l.CheckUpgradeGrant(&pb.CheckUpgradeGrantRequest{ActorId: 1}); status.Code(err) != codes.Unavailable {
		t.Fatal("必须复核实时授权")
	}
}
