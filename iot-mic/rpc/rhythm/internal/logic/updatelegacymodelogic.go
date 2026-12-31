package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// UpdateLegacyModeLogic 处理修改独立设备模式请求。
type UpdateLegacyModeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateLegacyModeLogic 绑定修改独立设备模式的依赖。
func NewUpdateLegacyModeLogic(ctx context.Context, s *svc.ServiceContext) *UpdateLegacyModeLogic {
	return &UpdateLegacyModeLogic{ctx: ctx, svcCtx: s}
}

// UpdateLegacyMode 修改独立设备模式。
func (l *UpdateLegacyModeLogic) UpdateLegacyMode(in *pb.LegacyEditMode) (*pb.LegacySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}
	if in.Id == nil {
		return nil, legacyInvalid
	}
	return legacySave(l.ctx, l.svcCtx, model.LegacyMode, in.Id, legacyInput{
		name: in.Name, nameEn: in.NameEn, icon: in.Icon, animation: in.Animation, color: in.Color,
		enabled: in.Enabled, sortOrder: in.SortOrder, rate: in.Rate,
		protocolValue: in.ProtocolValue, duration: in.DurationMinutes,
	})
}
