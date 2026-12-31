package deviceops

import (
	"context"

	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// CloseDeviceFault 登记最终结果并关闭故障单。
func CloseDeviceFault(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsCloseRequest) (types.OpsResult, error) {
	var out types.OpsResult
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	fault, err := request.ParseID(req.FaultId)
	if err != nil {
		return out, err
	}
	if !validText(req.Resolution) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CloseDeviceFault(ctx, &device.OpsCloseRequest{
		Access: access, DeviceId: id, FaultId: fault, Resolution: req.Resolution,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Id != fault {
		return out, status.ErrUnavailable
	}
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
