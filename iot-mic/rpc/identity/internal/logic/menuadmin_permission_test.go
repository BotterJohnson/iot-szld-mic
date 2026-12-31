package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestPermissionInput 验证动作编码、名称和显式启停参数在访问数据库前被校验。
func TestPermissionInput(t *testing.T) {
	s := &svc.ServiceContext{}
	create := NewCreatePermissionLogic(t.Context(), s)
	for _, request := range []*pb.MenuAdminCreatePermissionRequest{
		{Resource: "device", Action: "*", Name: "通配"},
		{Resource: "device", Action: "", Name: "空动作"},
		{Resource: "device.", Action: "read", Name: "多余分隔符"},
		{Resource: strings.Repeat("a", 64), Action: strings.Repeat("b", 64), Name: "编码过长"},
		{Resource: "device", Action: "update", Name: "  "},
	} {
		request.Client, request.ActorId = "web", 1
		if _, err := create.CreatePermission(request); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("未拒绝非法动作 %s: %v", request.Name, err)
		}
	}
	if _, err := NewUpdatePermissionLogic(t.Context(), s).UpdatePermission(&pb.MenuAdminUpdatePermissionRequest{ActorId: 1, Client: "web", Id: 2, Name: strings.Repeat("测", 101)}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("未拒绝超长名称 %v", err)
	}
	if _, err := NewSetPermissionStatusLogic(t.Context(), s).SetPermissionStatus(&pb.MenuAdminStatusRequest{ActorId: 1, Client: "web", Id: 2}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("未传状态不得视作停用 %v", err)
	}
}
