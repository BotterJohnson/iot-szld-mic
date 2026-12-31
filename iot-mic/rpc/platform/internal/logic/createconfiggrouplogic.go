package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreateConfigGroupLogic 处理新增参数分组请求。
type CreateConfigGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateConfigGroupLogic 为新增参数分组绑定平台服务。
func NewCreateConfigGroupLogic(ctx context.Context, s *svc.ServiceContext) *CreateConfigGroupLogic {
	return &CreateConfigGroupLogic{ctx: ctx, svcCtx: s}
}

// CreateConfigGroup 新增参数分组。
func (l *CreateConfigGroupLogic) CreateConfigGroup(in *pb.NewConfigGroup) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.CreateConfigGroup)
}
