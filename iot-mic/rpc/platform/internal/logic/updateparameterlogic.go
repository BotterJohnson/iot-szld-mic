package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdateParameterLogic 处理修改或启停系统参数请求。
type UpdateParameterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateParameterLogic 为修改或启停系统参数绑定平台服务。
func NewUpdateParameterLogic(ctx context.Context, s *svc.ServiceContext) *UpdateParameterLogic {
	return &UpdateParameterLogic{ctx: ctx, svcCtx: s}
}

// UpdateParameter 修改或启停系统参数。
func (l *UpdateParameterLogic) UpdateParameter(in *pb.EditParameter) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.UpdateParameter)
}
