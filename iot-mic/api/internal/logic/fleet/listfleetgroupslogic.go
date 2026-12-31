package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListFleetGroups 读取设备分组树。
func ListFleetGroups(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *struct{}) (types.FleetGroups, error) {
	var out types.FleetGroups
	in := &device.FleetDirectoryRequest{Access: access}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListFleetGroups(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return groupList(reply)
}
