package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdateDictItemLogic 处理修改或启停字典条目请求。
type UpdateDictItemLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateDictItemLogic 为修改或启停字典条目绑定平台服务。
func NewUpdateDictItemLogic(ctx context.Context, s *svc.ServiceContext) *UpdateDictItemLogic {
	return &UpdateDictItemLogic{ctx: ctx, svcCtx: s}
}

// UpdateDictItem 修改或启停字典条目。
func (l *UpdateDictItemLogic) UpdateDictItem(in *pb.EditDictItem) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.UpdateDictItem)
}
