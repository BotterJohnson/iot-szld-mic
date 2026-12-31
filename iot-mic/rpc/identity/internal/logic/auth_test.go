package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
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

// TestCatalogActions 目录读写各自显式授权，设备动作与完整管理员资格均不能替代。
func TestCatalogActions(t *testing.T) {
	const read, write = "device_catalog.read", "device_catalog.write"
	p := &pb.Profile{Roles: []string{"operator"}}
	p.Permissions = append(adminpolicy.Actions(), "device.read", "device.update")
	if allowed(p, read) || allowed(p, write) {
		t.Fatal("设备或管理权限被错误用于产品目录")
	}
	p.Permissions = []string{read}
	if !allowed(p, read) || allowed(p, write) {
		t.Error("仅有目录读取权限时只能查询")
	}
	p.Permissions = []string{write, "device_catalog.delete"}
	if !allowed(p, write) || allowed(p, read) || allowed(p, "device_catalog.delete") {
		t.Error("目录写入不隐含读取，未接入的动作不可使用")
	}
	p.Roles = nil
	if allowed(p, write) {
		t.Error("没有有效角色时仍可写入目录")
	}
}

// TestCatalogAuthentication 用同一会话复核撤权生效和写入授权来源不可用时的拒绝路径。
func TestCatalogAuthentication(t *testing.T) {
	ctx := t.Context()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	account := &webAccount{profile: &pb.Profile{UserId: 13, Roles: []string{"operator"}, Permissions: []string{"device_catalog.read"}}}
	deps := &svc.ServiceContext{Users: account, Sessions: session.New(cache)}
	tokens, err := deps.Sessions.Create(ctx, account.profile.UserId)
	if err != nil {
		t.Fatal("无法建立测试会话")
	}
	auth := NewAuthenticateLogic(ctx, deps)
	req := &pb.AuthenticateRequest{Action: "device_catalog.read", AccessToken: tokens.AccessToken}
	if _, err := auth.Authenticate(req); err != nil {
		t.Error("已授权的目录查询不要求设备范围")
	}
	account.profile.Permissions = []string{"device_catalog.write"}
	if _, err := auth.Authenticate(req); status.Code(err) != codes.PermissionDenied {
		t.Error("撤销读取权限后，旧会话仍可查询目录")
	}
	req.Action = "device_catalog.write"
	if _, err := auth.Authenticate(req); status.Code(err) != codes.Unavailable {
		t.Error("授权来源不可核实时应拒绝目录写入")
	}
}
