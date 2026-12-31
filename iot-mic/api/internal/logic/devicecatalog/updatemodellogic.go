package devicecatalog

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// UpdateModel 编辑型号，所属产品主键允许历史零值。
func UpdateModel(ctx context.Context, s *svc.ServiceContext, req *types.CatalogModelUpdateRequest) (types.CatalogWriteData, error) {
	var out types.CatalogWriteData
	if strings.TrimSpace(req.Name) == "" {
		return out, status.ErrBadRequest
	}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	productID, err := request.ParseID(req.ProductId)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.UpdateModel(ctx, &device.CatalogModelUpdateRequest{Id: &id, Name: req.Name, ProductId: &productID})
	return writeData(ctx, req.Id, reply, err)
}
