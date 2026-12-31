package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// ListLegacyModesLogic 处理分页查询独立设备模式请求。
type ListLegacyModesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListLegacyModesLogic 绑定分页查询独立设备模式的依赖。
func NewListLegacyModesLogic(ctx context.Context, s *svc.ServiceContext) *ListLegacyModesLogic {
	return &ListLegacyModesLogic{ctx: ctx, svcCtx: s}
}

// ListLegacyModes 分页查询独立设备模式。
func (l *ListLegacyModesLogic) ListLegacyModes(in *pb.LegacyPage) (*pb.LegacyModeList, error) {
	if in.GetActorId() <= 0 {
		return nil, legacyDenied
	}
	rows, total, err := legacyList(l.ctx, l.svcCtx, model.LegacyMode, model.LegacyFilter{Page: in.Page, PageSize: in.PageSize, Keyword: in.Keyword, Enabled: in.Enabled})
	if err != nil {
		return nil, err
	}
	out := &pb.LegacyModeList{Total: total}
	for _, v := range rows {
		out.Items = append(out.Items, &pb.LegacyMode{
			Id: v.ID, Code: v.Code, Name: v.Name, NameEn: v.NameEn, Icon: v.Icon, Animation: v.Animation, Color: v.Color, Enabled: v.Enabled, SortOrder: v.SortOrder,
			ProtocolValue: v.ProtocolValue, Rate: *v.Rate, DurationMinutes: v.DurationMinutes,
		})
	}
	return out, nil
}
