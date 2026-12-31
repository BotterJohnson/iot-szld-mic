package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLoginRejectsInvalidInput 身份服务须在访问数据库前拒绝非法账号、过长密码和缺失的可信来源。
func TestLoginRejectsInvalidInput(t *testing.T) {
	service := NewLoginLogic(t.Context(), &svc.ServiceContext{})
	for _, request := range []*pb.LoginRequest{
		{Username: " a", Password: "p", Source: "127.0.0.1"},
		{Username: strings.Repeat("人", 65), Password: "p", Source: "127.0.0.1"},
		{Username: "a", Password: strings.Repeat("a", 257), Source: "127.0.0.1"},
		{Username: "a", Password: "p"},
	} {
		if _, err := service.Login(request); status.Code(err) != codes.InvalidArgument {
			t.Errorf("参数校验失败 %v", status.Code(err))
		}
	}
}
