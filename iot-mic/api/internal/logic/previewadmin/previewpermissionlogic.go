// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package previewadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/devicepolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

// PreviewPermissionLogic 协调设备存在性校验和身份服务的预览。
type PreviewPermissionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 预览用户实际权限
func NewPreviewPermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PreviewPermissionLogic {
	return &PreviewPermissionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// PreviewPermission 保留零值编号，设备动作须先核验设备与字段，未核实不得转发。
func (l *PreviewPermissionLogic) PreviewPermission(actorID int64, req *types.PreviewPermissionRequest) (types.PreviewPermissionData, error) {
	var out types.PreviewPermissionData
	if req == nil || req.WriteFields == nil || req.Action == "" || req.Client != "web" && req.Client != "mini" {
		return out, status.ErrBadRequest
	}
	userID, err := request.ParseID(req.UserId)
	if err != nil {
		return out, err
	}
	in := &identity.PreviewPermissionRequest{ActorId: actorID, UserId: userID, Client: req.Client, Action: req.Action, WriteFields: req.WriteFields}
	creating := req.Action == "device.create" || req.Action == "device.import"
	existing := devicepolicy.Scoped(req.Action) && !creating
	if existing != (req.DeviceId != nil) || (creating || req.Action == "device.update") != (len(req.WriteFields) > 0) {
		return out, status.ErrBadRequest
	}
	var targets []int64
	if req.DeviceId != nil {
		id, err := request.ParseID(*req.DeviceId)
		if err != nil {
			return out, err
		}
		in.DeviceId = &id
		targets = append(targets, id)
	}
	if existing || creating {
		if l.svcCtx.Device == nil {
			return out, status.ErrUnavailable
		}
		middleware.MarkDispatch(l.ctx, "device")
		check, err := l.svcCtx.Device.ValidateGrantTargets(l.ctx, &device.ValidateGrantTargetsRequest{DeviceIds: targets, WriteFields: req.WriteFields})
		if err != nil {
			return out, err
		}
		if check == nil {
			return out, status.ErrUnavailable
		}
		if !check.Valid {
			return out, status.ErrBadRequest
		}
	}
	middleware.MarkDispatch(l.ctx, "identity")
	result, err := l.svcCtx.Identity.PreviewPermission(l.ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil {
		return out, status.ErrUnavailable
	}
	out.Allowed, out.ReasonCode = result.Allowed, result.ReasonCode
	out.ReadableFields = append([]string{}, result.ReadableFields...)
	out.WritableFields = append([]string{}, result.WritableFields...)
	out.Roles = make([]types.PreviewRole, 0, len(result.Roles))
	for _, role := range result.Roles {
		item := types.PreviewRole{RoleId: strconv.FormatInt(role.RoleId, 10), RoleCode: role.RoleCode, DeviceScope: role.DeviceScope,
			ActionMatched: role.ActionMatched, ScopeMatched: role.ScopeMatched, Matched: role.Matched,
			Fields: make([]types.PreviewField, 0, len(role.Fields)), Sources: make([]types.PreviewRoleSource, 0, len(role.Sources))}
		for _, src := range role.Sources {
			source := types.PreviewRoleSource{Kind: src.Kind, GroupName: src.GroupName}
			if src.GroupId != nil {
				id := strconv.FormatInt(*src.GroupId, 10)
				source.GroupId = &id
			}
			item.Sources = append(item.Sources, source)
		}
		for _, field := range role.Fields {
			item.Fields = append(item.Fields, types.PreviewField{Code: field.Code, AccessLevel: field.AccessLevel})
		}
		out.Roles = append(out.Roles, item)
	}
	return out, nil
}
