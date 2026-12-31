package logic

import (
	"context"
	"maps"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetGrantScopeLogic 提供设备授权选择和操作审计所需的范围。
type GetGrantScopeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetGrantScopeLogic 绑定当前请求和身份服务依赖。
func NewGetGrantScopeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGrantScopeLogic {
	return &GetGrantScopeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetGrantScope 按角色返回后台操作者能管理的设备及其可读字段。
func (l *GetGrantScopeLogic) GetGrantScope(in *pb.GetGrantScopeRequest) (*pb.GetGrantScopeReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "device_scope.read", "web"); err != nil {
		return nil, err
	}
	roles, err := actorGrants(l.ctx, l.svcCtx.DB, in.ActorId)
	if err != nil {
		return nil, adminError(err)
	}
	return &pb.GetGrantScopeReply{Scopes: roles.scopes()}, nil
}

// scopes 管理员可选择全部授权目标。其余账号逐角色保留动作、设备和可读字段，不授予实际设备操作。
func (a grantSet) scopes() []*pb.GrantScope {
	if a.full() {
		all := &pb.GrantScope{All: true}
		for _, field := range grantfields.All() {
			all.ReadableFields = append(all.ReadableFields, field.Code)
		}
		return []*pb.GrantScope{all}
	}
	return a.scopesFor("device_scope.read")
}

// scopesFor 只取同一有效角色覆盖的设备和可读字段，调用方按业务固定动作。
func (a grantSet) scopesFor(action string) []*pb.GrantScope {
	var result []*pb.GrantScope
	for _, id := range slices.Sorted(maps.Keys(a)) {
		role := a[id]
		if !role.permissions[action] || !(role.scope == "all" || role.scope == "selected" && len(role.devices) > 0) {
			continue
		}
		scope := &pb.GrantScope{All: role.scope == "all"}
		if !scope.All {
			scope.DeviceIds = slices.Sorted(maps.Keys(role.devices))
		}
		for code, access := range role.fields {
			if access != "read" && access != "write" {
				continue
			}
			name := grantfields.Canonical(code)
			if access == "write" && grantfields.Allowed(code, true) {
				scope.WritableFields = append(scope.WritableFields, code)
			}
			if grantfields.Allowed(name, false) && !slices.Contains(scope.ReadableFields, name) {
				scope.ReadableFields = append(scope.ReadableFields, name)
			}
		}
		slices.Sort(scope.ReadableFields)
		slices.Sort(scope.WritableFields)
		result = append(result, scope)
	}
	return result
}
