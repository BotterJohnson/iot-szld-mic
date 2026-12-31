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

// CreateModel 新增型号，编码作为文本传递。
func CreateModel(ctx context.Context, s *svc.ServiceContext, req *types.CatalogModelCreateRequest) (types.CatalogWriteData, error) {
	var out types.CatalogWriteData
	if req.Enabled == nil || strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		return out, status.ErrBadRequest
	}
	productID, err := request.ParseID(req.ProductId)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CreateModel(ctx, &device.CatalogModelCreateRequest{Enabled: req.Enabled, Code: req.Code, Name: req.Name, ProductId: &productID})
	return writeData(ctx, "", reply, err)
}
