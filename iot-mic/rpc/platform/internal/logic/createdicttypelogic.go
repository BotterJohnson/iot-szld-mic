package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreateDictTypeLogic 处理新增字典类型请求。
type CreateDictTypeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateDictTypeLogic 为新增字典类型绑定平台服务。
func NewCreateDictTypeLogic(ctx context.Context, s *svc.ServiceContext) *CreateDictTypeLogic {
	return &CreateDictTypeLogic{ctx: ctx, svcCtx: s}
}

// CreateDictType 新增字典类型。
func (l *CreateDictTypeLogic) CreateDictType(in *pb.NewDictType) (*pb.SettingSaved, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Settings.CreateDictType)
}
