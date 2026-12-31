package devicequery

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetDevice 核对回包主键，按设备服务逐字段判定的可读性返回最新上报。
func GetDevice(ctx context.Context, s *svc.ServiceContext, actorID int64, req *types.DeviceDetailRequest) (types.DeviceDetailData, error) {
	var out types.DeviceDetailData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	scopes, err := readScopes(ctx, s, actorID)
	if err != nil {
		return out, err
	}
	if len(scopes) == 0 {
		return out, status.ErrNotFound
	}
	middleware.MarkDispatch(ctx, "device")
	item, err := s.Device.GetDevice(ctx, &device.GetDeviceRequest{Id: id, Scopes: scopes})
	if err != nil {
		return out, err
	}
	if item == nil || item.Id != id {
		return out, status.ErrUnavailable
	}
	out.Id, out.DeviceNo, out.Sn, out.Name = req.Id, item.DeviceNo, item.Sn, item.Name
	// 无权时省略键。已授权时保留空值，不能把未上报转换成纪元时间或空版本。
	if item.CanReadHeartbeat {
		out.LastHeartbeatAt = &item.LastHeartbeatAt
	}
	if item.CanReadFirmware {
		out.FirmwareVersion = &item.FirmwareVersion
	}
	return out, nil
}
