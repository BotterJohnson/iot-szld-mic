// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package grantadmin

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReplaceRoleFieldsLogic 替换角色字段规则。
type ReplaceRoleFieldsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 替换角色字段授权
func NewReplaceRoleFieldsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRoleFieldsLogic {
	return &ReplaceRoleFieldsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ReplaceRoleFields 替换角色字段规则，操作者由本次认证结果提供。
func (l *ReplaceRoleFieldsLogic) ReplaceRoleFields(actorID int64, req *types.GrantAdminReplaceFieldsRequest) (out types.GrantAdminFieldsData, err error) {
	roleID, err := grantRole(req.Client, req.Id)
	if err != nil {
		return out, err
	}
	if req.Fields == nil {
		return out, status.ErrBadRequest
	}
	fields := make([]*identity.GrantAdminField, len(req.Fields))
	targets := &device.ValidateGrantTargetsRequest{}
	seen := make(map[string]bool, len(fields))
	for i, f := range req.Fields {
		if seen[f.Code] || f.Code == "" || f.AccessLevel != "read" && f.AccessLevel != "write" {
			return out, status.ErrBadRequest
		}
		seen[f.Code] = true
		fields[i] = &identity.GrantAdminField{Code: f.Code, AccessLevel: f.AccessLevel}
		targets.FieldCodes = append(targets.FieldCodes, f.Code)
		if f.AccessLevel == "write" {
			targets.WriteFields = append(targets.WriteFields, f.Code)
		}
	}
	if err := validateTargets(l.ctx, l.svcCtx.Device, targets); err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceRoleFields(l.ctx, &identity.GrantAdminReplaceFieldsRequest{ActorId: actorID, Client: req.Client, RoleId: roleID, Rules: &identity.GrantAdminFieldSet{Fields: fields}})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return fieldsData(reply), nil
}
