package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListFirmware 查询固件版本。
func ListFirmware(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaPage) (types.OtaFirmwares, error) {
	var out types.OtaFirmwares
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.ListFirmware(ctx, &device.OtaPage{Access: access, Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}

	if v.Total < 0 || len(v.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = v.Total
	out.Items = make([]types.OtaFirmware, 0, len(v.Items))
	for _, x := range v.Items {
		if x == nil {
			return out, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.OtaFirmware{Id: decimal(x.Id), HardwareId: decimal(x.HardwareId), HardwareCode: x.HardwareCode, Version: x.Version, FileId: decimal(x.FileId), Sha256: x.Sha256, ReleaseNotes: x.ReleaseNotes, Enabled: x.Enabled})
	}
	return out, nil
}
