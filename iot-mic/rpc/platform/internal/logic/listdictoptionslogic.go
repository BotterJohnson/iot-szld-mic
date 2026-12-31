package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListDictOptionsLogic 处理分页查询可选字典条目请求。
type ListDictOptionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListDictOptionsLogic 为分页查询可选字典条目绑定平台服务。
func NewListDictOptionsLogic(ctx context.Context, s *svc.ServiceContext) *ListDictOptionsLogic {
	return &ListDictOptionsLogic{ctx: ctx, svcCtx: s}
}

// ListDictOptions 分页查询可选字典条目。
func (l *ListDictOptionsLogic) ListDictOptions(in *pb.DictionaryOptionsQuery) (*pb.SettingDictItemList, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.ListDictOptions)
}
