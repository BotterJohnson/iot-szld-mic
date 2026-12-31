package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreateParameterLogic 处理新增系统参数请求。
type CreateParameterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateParameterLogic 为新增系统参数绑定平台服务。
func NewCreateParameterLogic(ctx context.Context, s *svc.ServiceContext) *CreateParameterLogic {
	return &CreateParameterLogic{ctx: ctx, svcCtx: s}
}

// CreateParameter 新增系统参数。
func (l *CreateParameterLogic) CreateParameter(in *pb.NewParameter) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.CreateParameter)
}
