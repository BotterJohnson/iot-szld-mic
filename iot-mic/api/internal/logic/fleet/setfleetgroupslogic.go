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

// SetFleetGroups 修改设备分组关系。
func SetFleetGroups(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetMembersRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetMembersRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	if req.GroupIds == nil {
		return out, status.ErrBadRequest
	}
	groups, err := ids(req.GroupIds)
	if err != nil {
		return out, err
	}
	in.GroupIds = groups
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.SetFleetGroups(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
