package roleadmin

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// roleReadProbe 模拟仅有角色查看权限的后台操作者，记录实际分派的角色查询。
type roleReadProbe struct {
	identity.Identity
	list *identity.RoleAdminListRequest
}

// Authenticate 仅授予 Web 角色查看权限，不授予小程序管理权限。
func (p *roleReadProbe) Authenticate(context.Context, *identity.AuthenticateRequest, ...grpc.CallOption) (*identity.Profile, error) {
	return &identity.Profile{UserId: 7, Permissions: []string{"role.read"}}, nil
}

// ListRoles 记录角色列表请求，确认越权请求未进入业务服务。
func (p *roleReadProbe) ListRoles(_ context.Context, in *identity.RoleAdminListRequest, _ ...grpc.CallOption) (*identity.RoleAdminList, error) {
	p.list = in
	return &identity.RoleAdminList{}, nil
}

// TestRoleAdminClientIsolation 同一操作者可以查询 Web 角色，缺少附加权限时小程序请求不得分派。
func TestRoleAdminClientIsolation(t *testing.T) {
	probe := &roleReadProbe{}
	handler := ListRolesHandler(&svc.ServiceContext{Identity: probe})
	// 使用相同的凭证，仅改变目标入口。
	query := func(client string) int {
		probe.list = nil
		req := httptest.NewRequest("GET", "https://example.test/api/v1/identity/roles?client="+client, nil)
		req.Header.Set("Authorization", "Bearer test")
		out := httptest.NewRecorder()
		handler(out, req)
		return out.Code
	}
	if query("web") != 200 || probe.list == nil || probe.list.ActorId != 7 || probe.list.Client != "web" {
		t.Fatal("Web 角色查询未使用会话主体")
	}
	if query("mini") == 200 || probe.list != nil {
		t.Fatal("缺少小程序管理权限时不能分派查询")
	}
}
