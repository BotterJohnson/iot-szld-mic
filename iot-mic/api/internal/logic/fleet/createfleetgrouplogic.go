package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// CreateFleetGroup 创建设备组。
func CreateFleetGroup(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetGroupCreateRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetGroupCreateRequest{Access: access}
	parentId, err := relation(req.ParentId)
	if err != nil {
		return out, err
	}
	in.ParentId = parentId
	in.Code = req.Code
	in.Name = req.Name
	if req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	in.Enabled = req.Enabled
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CreateFleetGroup(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, "", reply)
}
