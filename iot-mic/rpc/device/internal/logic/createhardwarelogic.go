package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateHardwareLogic 处理创建硬件码请求。
type CreateHardwareLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewCreateHardwareLogic 绑定本次请求与硬件码目录。
func NewCreateHardwareLogic(ctx context.Context, s *svc.ServiceContext) *CreateHardwareLogic {
	return &CreateHardwareLogic{ctx: ctx, store: s.Catalog}
}

// CreateHardware 创建硬件码。
func (l *CreateHardwareLogic) CreateHardware(in *pb.CatalogCreateRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	return createCatalog(l.ctx, l.store, model.HardwareKind, in.Code, in.Name, in.Enabled, nil)
}
