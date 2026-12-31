package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdateConfigGroupLogic 处理修改或启停参数分组请求。
type UpdateConfigGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateConfigGroupLogic 为修改或启停参数分组绑定平台服务。
func NewUpdateConfigGroupLogic(ctx context.Context, s *svc.ServiceContext) *UpdateConfigGroupLogic {
	return &UpdateConfigGroupLogic{ctx: ctx, svcCtx: s}
}

// UpdateConfigGroup 修改或启停参数分组。
func (l *UpdateConfigGroupLogic) UpdateConfigGroup(in *pb.EditConfigGroup) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.UpdateConfigGroup)
}
