package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// CreateLegacyModeLogic 处理新增独立设备模式请求。
type CreateLegacyModeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateLegacyModeLogic 绑定新增独立设备模式的依赖。
func NewCreateLegacyModeLogic(ctx context.Context, s *svc.ServiceContext) *CreateLegacyModeLogic {
	return &CreateLegacyModeLogic{ctx: ctx, svcCtx: s}
}

// CreateLegacyMode 新增独立设备模式。
func (l *CreateLegacyModeLogic) CreateLegacyMode(in *pb.LegacyNewMode) (*pb.LegacySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}

	return legacySave(l.ctx, l.svcCtx, model.LegacyMode, nil, legacyInput{
		code: in.Code, name: in.Name, nameEn: in.NameEn, icon: in.Icon, animation: in.Animation, color: in.Color,
		enabled: in.Enabled, sortOrder: in.SortOrder, rate: in.Rate,
		protocolValue: in.ProtocolValue, duration: in.DurationMinutes,
	})
}
