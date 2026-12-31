package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// UpdatePrescriptionGroupLogic 处理修改一级处方分类请求。
type UpdatePrescriptionGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdatePrescriptionGroupLogic 绑定修改一级处方分类的依赖。
func NewUpdatePrescriptionGroupLogic(ctx context.Context, s *svc.ServiceContext) *UpdatePrescriptionGroupLogic {
	return &UpdatePrescriptionGroupLogic{ctx: ctx, svcCtx: s}
}

// UpdatePrescriptionGroup 修改一级处方分类。
func (l *UpdatePrescriptionGroupLogic) UpdatePrescriptionGroup(in *pb.LegacyEditGroup) (*pb.LegacySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}
	if in.Id == nil {
		return nil, legacyInvalid
	}
	return legacySave(l.ctx, l.svcCtx, model.LegacyGroup, in.Id, legacyInput{
		name: in.Name, nameEn: in.NameEn, icon: in.Icon, animation: in.Animation, color: in.Color,
		enabled: in.Enabled, sortOrder: in.SortOrder, rate: in.Rate,
	})
}
