package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// GetEffectiveParameterLogic 处理按键读取有效参数请求。
type GetEffectiveParameterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetEffectiveParameterLogic 为按键读取有效参数绑定平台服务。
func NewGetEffectiveParameterLogic(ctx context.Context, s *svc.ServiceContext) *GetEffectiveParameterLogic {
	return &GetEffectiveParameterLogic{ctx: ctx, svcCtx: s}
}

// GetEffectiveParameter 按键读取有效参数。
func (l *GetEffectiveParameterLogic) GetEffectiveParameter(in *pb.ParameterLookup) (*pb.SettingParameter, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.GetEffectiveParameter)
}
