package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// UpdateLegacyPrescriptionLogic 处理修改二级处方请求。
type UpdateLegacyPrescriptionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateLegacyPrescriptionLogic 绑定修改二级处方的依赖。
func NewUpdateLegacyPrescriptionLogic(ctx context.Context, s *svc.ServiceContext) *UpdateLegacyPrescriptionLogic {
	return &UpdateLegacyPrescriptionLogic{ctx: ctx, svcCtx: s}
}

// UpdateLegacyPrescription 修改二级处方。
func (l *UpdateLegacyPrescriptionLogic) UpdateLegacyPrescription(in *pb.LegacyEditRx) (*pb.LegacySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}
	if in.Id == nil {
		return nil, legacyInvalid
	}
	return legacySave(l.ctx, l.svcCtx, model.LegacyRx, in.Id, legacyInput{
		name: in.Name, nameEn: in.NameEn, icon: in.Icon, animation: in.Animation, color: in.Color,
		enabled: in.Enabled, sortOrder: in.SortOrder, rate: in.Rate,
		protocolValue: in.ProtocolValue, duration: in.DurationMinutes,
		groupID: in.GroupId,
	})
}
