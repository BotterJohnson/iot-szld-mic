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

// UpdateFleetGroup 修改设备组或移动父级。
func UpdateFleetGroup(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetGroupUpdateRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetGroupUpdateRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	parentId, err := relation(req.ParentId)
	if err != nil {
		return out, err
	}
	in.ParentId = parentId
	in.Name = req.Name
	if req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	in.Enabled = req.Enabled
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.UpdateFleetGroup(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
