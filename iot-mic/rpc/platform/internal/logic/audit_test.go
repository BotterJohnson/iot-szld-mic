package logic

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRejectInvalidLogin 审计拒绝未识别用户的成功事件、未知结果和非法关联号。
func TestRejectInvalidLogin(t *testing.T) {
	logic := NewRecordLoginLogic(t.Context(), &svc.ServiceContext{})
	for _, in := range []*pb.RecordLoginRequest{
		{Result: "success", RequestId: "test-1"},
		{Result: "other", RequestId: "test-2"},
		{Result: "failure", RequestId: "Bearer sensitive"},
	} {
		if _, err := logic.RecordLogin(in); status.Code(err) != codes.InvalidArgument {
			t.Errorf("非法审计请求应拒绝，得到 %v", err)
		}
	}
}
