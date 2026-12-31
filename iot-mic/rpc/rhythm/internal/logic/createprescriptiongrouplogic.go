package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// CreatePrescriptionGroupLogic 处理新增一级处方分类请求。
type CreatePrescriptionGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreatePrescriptionGroupLogic 绑定新增一级处方分类的依赖。
func NewCreatePrescriptionGroupLogic(ctx context.Context, s *svc.ServiceContext) *CreatePrescriptionGroupLogic {
	return &CreatePrescriptionGroupLogic{ctx: ctx, svcCtx: s}
}

// CreatePrescriptionGroup 新增一级处方分类。
func (l *CreatePrescriptionGroupLogic) CreatePrescriptionGroup(in *pb.LegacyNewGroup) (*pb.LegacySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}

	return legacySave(l.ctx, l.svcCtx, model.LegacyGroup, nil, legacyInput{
		code: in.Code, name: in.Name, nameEn: in.NameEn, icon: in.Icon, animation: in.Animation, color: in.Color,
		enabled: in.Enabled, sortOrder: in.SortOrder, rate: in.Rate,
	})
}
