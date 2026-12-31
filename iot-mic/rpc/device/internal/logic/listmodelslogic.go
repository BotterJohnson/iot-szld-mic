package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListModelsLogic 处理分页查询型号请求。
type ListModelsLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewListModelsLogic 绑定本次请求与型号目录。
func NewListModelsLogic(ctx context.Context, s *svc.ServiceContext) *ListModelsLogic {
	return &ListModelsLogic{ctx: ctx, store: s.Catalog}
}

// ListModels 分页查询型号。
func (l *ListModelsLogic) ListModels(in *pb.CatalogModelListRequest) (*pb.CatalogModelListResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	items, total, err := catalogPage(l.ctx, l.store, model.ModelKind, in.Keyword, in.Enabled, in.ProductId, in.Page, in.PageSize)
	if err != nil {
		return nil, err
	}
	out := &pb.CatalogModelListResponse{Total: total}
	for _, item := range items {
		// 产品停用不改变型号自身状态，必须分别返回两个开关。
		if item.ProductID == nil {
			return nil, status.Error(codes.Unavailable, "型号缺少所属产品")
		}
		out.Items = append(out.Items, &pb.CatalogModelItem{
			Id: item.ID, Code: item.Code, Name: item.Name, Enabled: item.Enabled,
			ProductId: *item.ProductID, ProductEnabled: item.ProductEnabled,
		})
	}
	return out, nil
}
