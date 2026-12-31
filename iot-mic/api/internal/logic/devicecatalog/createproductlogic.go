package devicecatalog

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// CreateProduct 新增产品，编码作为文本传递。
func CreateProduct(ctx context.Context, s *svc.ServiceContext, req *types.CatalogCreateRequest) (types.CatalogWriteData, error) {
	var out types.CatalogWriteData
	if req.Enabled == nil || strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CreateProduct(ctx, &device.CatalogCreateRequest{Enabled: req.Enabled, Code: req.Code, Name: req.Name})
	return writeData(ctx, "", reply, err)
}
