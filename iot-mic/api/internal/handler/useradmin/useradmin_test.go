package useradmin

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// userAdminGatewayProbe 模拟身份 RPC，记录可信操作者和实际业务请求。
type userAdminGatewayProbe struct {
	identity.Identity
	action string
	list   *identity.UserAdminListRequest
	create *identity.UserAdminCreateRequest
}

// Authenticate 提供可精确表示的大整数操作者和当前请求所需动作。
func (p *userAdminGatewayProbe) Authenticate(_ context.Context, r *identity.AuthenticateRequest, _ ...grpc.CallOption) (*identity.Profile, error) {
	p.action = r.Action
	return &identity.Profile{UserId: 9007199254740993, Roles: []string{"operator"}, Permissions: []string{r.Action}}, nil
}

// ListUsers 记录分页条件并返回超出浏览器安全整数范围的编号。
func (p *userAdminGatewayProbe) ListUsers(_ context.Context, r *identity.UserAdminListRequest, _ ...grpc.CallOption) (*identity.UserAdminListReply, error) {
	p.list = r
	return &identity.UserAdminListReply{Total: 1, Items: []*identity.UserAdminItem{{Id: 9007199254740993, Client: "web", DisplayName: "测试"}}}, nil
}

// TestUserAdminListHandler 检查受保护查询使用会话主体并保留显式 false 和大整数。
func TestUserAdminListHandler(t *testing.T) {
	p := &userAdminGatewayProbe{}
	handler := ListUsersHandler(&svc.ServiceContext{Identity: p})
	req := httptest.NewRequest("GET", "https://example.test/api/v1/identity/users?client=web&enabled=false", nil)
	req.Header.Set("Authorization", "Bearer test")
	req.Header.Set("X-Actor-ID", "55")
	out := httptest.NewRecorder()
	handler(out, req)
	if out.Code != 200 || p.action != "user.read" || p.list == nil || p.list.ActorId != 9007199254740993 || p.list.Enabled == nil || *p.list.Enabled || p.list.Page != 1 || p.list.PageSize != 20 ||
		!strings.Contains(out.Body.String(), `"id":"9007199254740993"`) {
		t.Fatalf("会话身份、查询筛选、默认分页或编号错误，HTTP %d", out.Code)
	}
}

// CreateUser 返回合成账号编号，避免测试依赖真实身份服务。
func (p *userAdminGatewayProbe) CreateUser(_ context.Context, r *identity.UserAdminCreateRequest, _ ...grpc.CallOption) (*identity.UserAdminWriteReply, error) {
	p.create = r
	return &identity.UserAdminWriteReply{Id: -9007199254740993}, nil
}

// TestUserAdminCreateHandler 伪造主体、手机号验证状态和越权操作不得进入业务 RPC。
func TestUserAdminCreateHandler(t *testing.T) {
	p := &userAdminGatewayProbe{}
	handler := CreateUserHandler(&svc.ServiceContext{Identity: p})
	// 每次构造独立请求，避免前一次正文或请求头影响结果。
	send := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "https://example.test/api/v1/identity/users", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer test")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Actor-ID", "55")
		out := httptest.NewRecorder()
		handler(out, req)
		return out
	}
	for _, body := range []string{
		`{"actorId":"55","client":"web","username":"sample","displayName":"测试"}`,
		`{"client":"web","username":"sample","displayName":"测试","mobileVerified":true}`,
		`{"client":"web","username":"sample","displayName":"测试","enabled":true}`,
		`{"client":"web","username":"sample","displayName":"测试","profile":{"avatarKey":"someone/else.png"}}`,
		`{"client":"mini","mobile":"13000000000","displayName":"测试"}`,
	} {
		if out := send(body); out.Code < 400 || p.create != nil {
			t.Fatalf("应拒绝无效账号创建，HTTP %d", out.Code)
		}
	}
	out := send(`{"client":"web","username":"sample","displayName":"测试","password":"test-never-echo"}`)
	if out.Code != 200 || p.action != "user.create" || p.create == nil || p.create.ActorId != 9007199254740993 || p.create.Password != "test-never-echo" || strings.Contains(out.Body.String(), "test-never-echo") || !strings.Contains(out.Body.String(), `"id":"-9007199254740993"`) {
		t.Fatalf("建号主体、编号或响应脱敏错误，HTTP %d", out.Code)
	}
}
