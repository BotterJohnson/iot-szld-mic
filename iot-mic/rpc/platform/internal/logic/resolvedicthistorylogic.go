package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ResolveDictHistoryLogic 处理回显历史字典值请求。
type ResolveDictHistoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewResolveDictHistoryLogic 为回显历史字典值绑定平台服务。
func NewResolveDictHistoryLogic(ctx context.Context, s *svc.ServiceContext) *ResolveDictHistoryLogic {
	return &ResolveDictHistoryLogic{ctx: ctx, svcCtx: s}
}

// ResolveDictHistory 回显历史字典值。
func (l *ResolveDictHistoryLogic) ResolveDictHistory(in *pb.DictionaryHistoryQuery) (*pb.SettingDictItem, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.ResolveDictHistory)
}
