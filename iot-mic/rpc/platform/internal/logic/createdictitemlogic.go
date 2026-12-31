package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreateDictItemLogic 处理新增字典条目请求。
type CreateDictItemLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateDictItemLogic 为新增字典条目绑定平台服务。
func NewCreateDictItemLogic(ctx context.Context, s *svc.ServiceContext) *CreateDictItemLogic {
	return &CreateDictItemLogic{ctx: ctx, svcCtx: s}
}

// CreateDictItem 新增字典条目。
func (l *CreateDictItemLogic) CreateDictItem(in *pb.NewDictItem) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.CreateDictItem)
}
