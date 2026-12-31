package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetFleetGroups 查看设备的直接所属组。
func GetFleetGroups(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetTargetRequest) (types.FleetGroups, error) {
	var out types.FleetGroups
	in := &device.FleetTargetRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetFleetGroups(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return groupList(reply)
}
