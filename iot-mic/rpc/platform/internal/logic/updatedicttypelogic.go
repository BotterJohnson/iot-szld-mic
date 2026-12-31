package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdateDictTypeLogic 处理修改或启停字典类型请求。
type UpdateDictTypeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateDictTypeLogic 为修改或启停字典类型绑定平台服务。
func NewUpdateDictTypeLogic(ctx context.Context, s *svc.ServiceContext) *UpdateDictTypeLogic {
	return &UpdateDictTypeLogic{ctx: ctx, svcCtx: s}
}

// UpdateDictType 修改或启停字典类型。
func (l *UpdateDictTypeLogic) UpdateDictType(in *pb.EditDictType) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.UpdateDictType)
}
