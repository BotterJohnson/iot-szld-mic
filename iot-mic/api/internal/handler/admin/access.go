// Package admin 复用管理端的身份、参数与审计边界，具体动作由各路由静态绑定。
package admin

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// SessionRead 仅用于刷新本人会话，审计保留固定动作，不依赖任一菜单权限。
const SessionRead = "session.view"

// permissionsKey 只在当前请求内持有本次身份核验的权限。
type permissionsKey struct{}

// deviceAccessKey 只在当前请求内保留身份服务核验的主体与本次业务动作对应的有效角色。
type deviceAccessKey struct{}

// DeviceAccess 把本次鉴权的角色范围逐项转为设备契约，调用方不能从查询参数覆盖。
func DeviceAccess(ctx context.Context) *device.DeviceAccess {
	p, _ := ctx.Value(deviceAccessKey{}).(*identity.Profile)
	access := &device.DeviceAccess{ActorId: p.GetUserId()}
	for _, role := range p.GetActionScopes() {
		if role != nil {
			access.Scopes = append(access.Scopes, &device.GrantDeviceScope{
				All: role.All, DeviceIds: role.DeviceIds, ReadableFields: role.ReadableFields, WritableFields: role.WritableFields,
			})
		}
	}
	return access
}

// Allows 检查已核验主体的附加权限，服务端仍按角色来源复核组合规则。
func Allows(ctx context.Context, action string) bool {
	permissions, _ := ctx.Value(permissionsKey{}).([]string)
	return slices.Contains(permissions, action)
}

// Protected 每次请求按固定动作核验身份，不跨请求缓存权限或资料。
func Protected(s *svc.ServiceContext, action string, next func(http.ResponseWriter, *http.Request, *identity.Profile)) http.HandlerFunc {
	// 请求独享资料变量，避免并发处理不同用户时串用。
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var profile *identity.Profile
		// 来源查询除独立动作外必须有查看记录的权限。
		authorize := func(ctx context.Context, token, action string) (middleware.Principal, error) {
			if action == SessionRead {
				action = ""
			}
			p, err := s.Identity.Authenticate(ctx, &identity.AuthenticateRequest{AccessToken: token, Action: action})
			if err != nil {
				return middleware.Principal{}, err
			}
			if p.GetUserId() <= 0 {
				return middleware.Principal{}, status.ErrUnavailable
			}
			if action != "" && !slices.Contains(p.Permissions, action) || action == "login_log.source" && !slices.Contains(p.Permissions, "login_log.view") {
				return middleware.Principal{}, status.ErrForbidden
			}
			profile = p
			return middleware.Principal{ID: strconv.FormatInt(p.UserId, 10)}, nil
		}
		// 只记录受信主体、固定动作及分派结果，不写入请求头和完整查询。
		audit := func(event middleware.AuditEvent) {
			logx.WithContext(r.Context()).Infow("管理端访问", logx.Field("audit", event))
		}
		// 授权后仅使用身份服务核准的当次资料。
		handle := func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), permissionsKey{}, profile.Permissions)
			next(w, r.WithContext(context.WithValue(ctx, deviceAccessKey{}, profile)), profile)
		}
		middleware.Require(action, authorize, audit)(handle)(w, r)
	}
}
