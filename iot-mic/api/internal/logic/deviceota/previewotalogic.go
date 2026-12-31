package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// PreviewOta 预览升级目标并保存待放行批次。
func PreviewOta(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaPreview) (types.OtaTaskView, error) {
	var out types.OtaTaskView
	fw, err := request.ParseID(req.FirmwareId)
	if err != nil {
		return out, err
	}
	if len(req.DeviceIds) == 0 || len(req.DeviceIds) > 200 || req.BatchSize < 1 || req.BatchSize > 200 {
		return out, status.ErrBadRequest
	}
	ids := make([]int64, 0, len(req.DeviceIds))
	for _, raw := range req.DeviceIds {
		id, err := request.ParseID(raw)
		if err != nil {
			return out, err
		}
		ids = append(ids, id)
	}
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.PreviewOta(ctx, &device.OtaPreview{Access: access, FirmwareId: fw, DeviceIds: ids, BatchSize: req.BatchSize})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	changed(ctx, "firmware_id", "device_ids", "batch_size")
	return taskView(v)
}
