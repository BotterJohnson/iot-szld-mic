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

// UpdateHardware 编辑硬件码，仅传递可修改的名称。
func UpdateHardware(ctx context.Context, s *svc.ServiceContext, req *types.CatalogUpdateRequest) (types.CatalogWriteData, error) {
	var out types.CatalogWriteData
	if strings.TrimSpace(req.Name) == "" {
		return out, status.ErrBadRequest
	}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.UpdateHardware(ctx, &device.CatalogUpdateRequest{Id: &id, Name: req.Name})
	return writeData(ctx, req.Id, reply, err)
}
