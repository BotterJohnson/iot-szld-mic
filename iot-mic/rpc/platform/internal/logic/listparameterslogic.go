package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListParametersLogic 处理分页检索系统参数请求。
type ListParametersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListParametersLogic 为分页检索系统参数绑定平台服务。
func NewListParametersLogic(ctx context.Context, s *svc.ServiceContext) *ListParametersLogic {
	return &ListParametersLogic{ctx: ctx, svcCtx: s}
}

// ListParameters 分页检索系统参数。
func (l *ListParametersLogic) ListParameters(in *pb.ParameterPage) (*pb.SettingParameterList, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.ListParameters)
}
