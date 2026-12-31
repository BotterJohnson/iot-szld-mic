package roleadmin

import (
	"context"
	"errors"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// roleAssignmentClient 只记录登记直授时发往身份服务的强类型参数。
type roleAssignmentClient struct {
	identity.Identity
	received *identity.RoleAdminReplaceRequest
}

// ReplaceUserRoles 回显目标编号，保留请求以检查空数组和零值在跨端传递时未被改写。
func (c *roleAssignmentClient) ReplaceUserRoles(_ context.Context, in *identity.RoleAdminReplaceRequest, _ ...grpc.CallOption) (*identity.RoleAdminResult, error) {
	c.received = in
	return &identity.RoleAdminResult{Id: in.Id}, nil
}

// TestRoleAssignment 确认缺省数组和非法编号不分派，显式空集合、零以及负编号能传递。
func TestRoleAssignment(t *testing.T) {
	client := &roleAssignmentClient{}
	l := NewReplaceUserRolesLogic(t.Context(), &svc.ServiceContext{Identity: client})
	req := &types.RoleAdminReplaceRequest{Client: "mini", Id: "-4"}
	for _, roles := range [][]string{nil, {"bad"}} {
		req.RoleIds = roles
		if _, err := l.ReplaceUserRoles(10, req); !errors.Is(err, status.ErrBadRequest) || client.received != nil {
			t.Fatal("无效角色集合已分派")
		}
	}
	req.RoleIds = []string{}
	if res, err := l.ReplaceUserRoles(10, req); err != nil || res.Id != "-4" || client.received.GetRoles() == nil || len(client.received.Roles.RoleIds) != 0 {
		t.Fatal("显式清空未传递")
	}
	req.RoleIds = []string{"0", "-9223372036854775808"}
	if _, err := l.ReplaceUserRoles(10, req); err != nil {
		t.Fatal("有符号角色编号未被接受")
	}
	in := client.received
	if in.Client != "mini" || in.ActorId != 10 || in.Id != -4 || len(in.Roles.RoleIds) != 2 || in.Roles.RoleIds[0] != 0 || in.Roles.RoleIds[1] != -9223372036854775808 {
		t.Fatal("角色编号或主体不一致")
	}
}
