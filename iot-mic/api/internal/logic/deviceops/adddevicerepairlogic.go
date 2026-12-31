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

// AddDeviceRepair 追加故障维修记录。
func AddDeviceRepair(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsRepairRequest) (types.OpsResult, error) {
	var out types.OpsResult
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	fault, err := request.ParseID(req.FaultId)
	if err != nil {
		return out, err
	}
	if !validText(req.Detail) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.AddDeviceRepair(ctx, &device.OpsRepairRequest{
		Access: access, DeviceId: id, FaultId: fault, Detail: req.Detail,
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
