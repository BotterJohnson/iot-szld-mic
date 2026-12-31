package deviceops

import (
	"context"
	"slices"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ReportDeviceFault 登记人工故障和已核验的私有图片。
func ReportDeviceFault(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsReportRequest) (types.OpsResult, error) {
	var out types.OpsResult
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if !validText(req.Description) || len(req.FileIds) > 9 {
		return out, status.ErrBadRequest
	}
	files := make([]int64, 0, len(req.FileIds))
	for _, raw := range req.FileIds {
		file, err := request.ParseID(raw)
		if err != nil || slices.Contains(files, file) {
			return out, status.ErrBadRequest
		}
		files = append(files, file)
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ReportDeviceFault(ctx, &device.OpsReportRequest{
		Access: access, DeviceId: id, Description: req.Description, FileIds: files,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Id <= 0 {
		return out, status.ErrUnavailable
	}
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
