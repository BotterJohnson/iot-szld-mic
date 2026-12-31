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

// GetDeviceFault 读取故障详情、附件编号和维修时间线。
func GetDeviceFault(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsFaultRequest) (types.OpsFaultDetail, error) {
	var out types.OpsFaultDetail
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	fault, err := request.ParseID(req.FaultId)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetDeviceFault(ctx, &device.OpsFaultRequest{
		Access: access, DeviceId: id, FaultId: fault,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Fault == nil || reply.Fault.Id != fault {
		return out, status.ErrUnavailable
	}
	out.Fault = mapFault(reply.Fault)
	out.FileIds = make([]string, 0, len(reply.FileIds))
	for _, file := range reply.FileIds {
		out.FileIds = append(out.FileIds, strconv.FormatInt(file, 10))
	}
	out.Repairs, err = items(reply.Repairs, mapRepair)
	return out, err
}
