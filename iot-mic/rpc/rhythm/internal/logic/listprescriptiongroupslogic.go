package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// ListPrescriptionGroupsLogic 处理分页查询一级处方分类请求。
type ListPrescriptionGroupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPrescriptionGroupsLogic 绑定分页查询一级处方分类的依赖。
func NewListPrescriptionGroupsLogic(ctx context.Context, s *svc.ServiceContext) *ListPrescriptionGroupsLogic {
	return &ListPrescriptionGroupsLogic{ctx: ctx, svcCtx: s}
}

// ListPrescriptionGroups 分页查询一级处方分类。
func (l *ListPrescriptionGroupsLogic) ListPrescriptionGroups(in *pb.LegacyPage) (*pb.LegacyGroupList, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}
	rows, total, err := legacyList(l.ctx, l.svcCtx, model.LegacyGroup, model.LegacyFilter{Page: in.Page, PageSize: in.PageSize, Keyword: in.Keyword, Enabled: in.Enabled})
	if err != nil {
		return nil, err
	}
	out := &pb.LegacyGroupList{Total: total}
	for _, v := range rows {
		out.Items = append(out.Items, &pb.LegacyGroup{
			Id: v.ID, Code: v.Code, Name: v.Name, NameEn: v.NameEn, Icon: v.Icon, Animation: v.Animation, Color: v.Color, Enabled: v.Enabled, SortOrder: v.SortOrder,
			Rate: v.Rate,
		})
	}
	return out, nil
}
