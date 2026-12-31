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

// PreviewFleetModel 预览改型号后的能力。
func PreviewFleetModel(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetPreviewRequest) (types.FleetPreview, error) {
	var out types.FleetPreview
	in := &device.FleetPreviewRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	modelId, err := relation(req.ModelId)
	if err != nil {
		return out, err
	}
	in.ModelId = modelId
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.PreviewFleetModel(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Confirmation = reply.Confirmation
	out.Items = make([]types.FleetDelta, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil {
			return types.FleetPreview{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.FleetDelta{Id: textID(item.Id), Code: item.Code, Name: item.Name, Before: item.Before, After: item.After, Override: item.Override})
	}
	return out, nil
}
