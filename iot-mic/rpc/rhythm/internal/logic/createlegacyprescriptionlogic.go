package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// CreateLegacyPrescriptionLogic 处理新增二级处方请求。
type CreateLegacyPrescriptionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateLegacyPrescriptionLogic 绑定新增二级处方的依赖。
func NewCreateLegacyPrescriptionLogic(ctx context.Context, s *svc.ServiceContext) *CreateLegacyPrescriptionLogic {
	return &CreateLegacyPrescriptionLogic{ctx: ctx, svcCtx: s}
}

// CreateLegacyPrescription 新增二级处方。
func (l *CreateLegacyPrescriptionLogic) CreateLegacyPrescription(in *pb.LegacyNewRx) (*pb.LegacySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}

	return legacySave(l.ctx, l.svcCtx, model.LegacyRx, nil, legacyInput{
		code: in.Code, name: in.Name, nameEn: in.NameEn, icon: in.Icon, animation: in.Animation, color: in.Color,
		enabled: in.Enabled, sortOrder: in.SortOrder, rate: in.Rate,
		protocolValue: in.ProtocolValue, duration: in.DurationMinutes,
		groupID: in.GroupId,
	})
}
