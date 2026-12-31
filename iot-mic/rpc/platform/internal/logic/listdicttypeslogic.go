package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListDictTypesLogic 处理分页检索字典类型请求。
type ListDictTypesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListDictTypesLogic 为分页检索字典类型绑定平台服务。
func NewListDictTypesLogic(ctx context.Context, s *svc.ServiceContext) *ListDictTypesLogic {
	return &ListDictTypesLogic{ctx: ctx, svcCtx: s}
}

// ListDictTypes 分页检索字典类型。
func (l *ListDictTypesLogic) ListDictTypes(in *pb.SettingPage) (*pb.SettingDictTypeList, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.ListDictTypes)
}
