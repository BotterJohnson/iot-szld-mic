package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateModelLogic 处理创建型号请求。
type CreateModelLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewCreateModelLogic 绑定本次请求与型号目录。
func NewCreateModelLogic(ctx context.Context, s *svc.ServiceContext) *CreateModelLogic {
	return &CreateModelLogic{ctx: ctx, store: s.Catalog}
}

// CreateModel 创建型号。
func (l *CreateModelLogic) CreateModel(in *pb.CatalogModelCreateRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	return createCatalog(l.ctx, l.store, model.ModelKind, in.Code, in.Name, in.Enabled, in.ProductId)
}
