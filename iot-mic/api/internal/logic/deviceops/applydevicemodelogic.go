package deviceops

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ApplyDeviceMode 提交模式切换指令。
func ApplyDeviceMode(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsModeRequest) (types.OpsCommand, error) {
	var out types.OpsCommand
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if !requestKey.MatchString(req.RequestId) || req.ModeValue == nil || *req.ModeValue < 0 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ApplyDeviceMode(ctx, &device.OpsModeRequest{
		Access: access, DeviceId: id, RequestId: req.RequestId, ModeValue: req.ModeValue,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.RequestId != req.RequestId {
		return out, status.ErrUnavailable
	}
	return mapCommand(reply), nil
}
