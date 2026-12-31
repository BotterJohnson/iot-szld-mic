package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListDictItemsLogic 处理分页检索字典条目请求。
type ListDictItemsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListDictItemsLogic 为分页检索字典条目绑定平台服务。
func NewListDictItemsLogic(ctx context.Context, s *svc.ServiceContext) *ListDictItemsLogic {
	return &ListDictItemsLogic{ctx: ctx, svcCtx: s}
}

// ListDictItems 分页检索字典条目。
func (l *ListDictItemsLogic) ListDictItems(in *pb.DictionaryItemPage) (*pb.SettingDictItemList, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.ListDictItems)
}
