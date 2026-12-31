package devicecatalog

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// SetProductStatus 启停产品，要求显式提供目标状态。
func SetProductStatus(ctx context.Context, s *svc.ServiceContext, req *types.CatalogStatusRequest) (types.CatalogWriteData, error) {
	var out types.CatalogWriteData
	if req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.SetProductStatus(ctx, &device.CatalogStatusRequest{Id: &id, Enabled: req.Enabled})
	return writeData(ctx, req.Id, reply, err)
}
