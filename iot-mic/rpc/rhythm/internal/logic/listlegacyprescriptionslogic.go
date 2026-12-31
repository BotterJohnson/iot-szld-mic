package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// ListLegacyPrescriptionsLogic 处理分页查询二级处方请求。
type ListLegacyPrescriptionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListLegacyPrescriptionsLogic 绑定分页查询二级处方的依赖。
func NewListLegacyPrescriptionsLogic(ctx context.Context, s *svc.ServiceContext) *ListLegacyPrescriptionsLogic {
	return &ListLegacyPrescriptionsLogic{ctx: ctx, svcCtx: s}
}

// ListLegacyPrescriptions 分页查询二级处方。
func (l *ListLegacyPrescriptionsLogic) ListLegacyPrescriptions(in *pb.LegacyRxPage) (*pb.LegacyRxList, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}
	rows, total, err := legacyList(l.ctx, l.svcCtx, model.LegacyRx, model.LegacyFilter{Page: in.Page, PageSize: in.PageSize, Keyword: in.Keyword, Enabled: in.Enabled, GroupID: in.GroupId})
	if err != nil {
		return nil, err
	}
	out := &pb.LegacyRxList{Total: total}
	for _, v := range rows {
		out.Items = append(out.Items, &pb.LegacyRx{
			Id: v.ID, Code: v.Code, Name: v.Name, NameEn: v.NameEn, Icon: v.Icon, Animation: v.Animation, Color: v.Color, Enabled: v.Enabled, SortOrder: v.SortOrder,
			ProtocolValue: v.ProtocolValue, Rate: *v.Rate, DurationMinutes: v.DurationMinutes,
			GroupId: *v.GroupID, GroupEnabled: v.GroupEnabled,
		})
	}
	return out, nil
}
