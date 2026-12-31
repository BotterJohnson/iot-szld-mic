package deviceota

import (
	"context"
	"encoding/base64"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// GetFaultImage 查看已绑定的故障图片。
func GetFaultImage(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaImageQuery) (types.OtaImageData, error) {
	var out types.OtaImageData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	file, err := request.ParseID(req.FileId)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	ok, err := s.Device.VerifyFaultImage(ctx, &device.VerifyFaultImageRequest{Access: access, DeviceId: id, FileId: file})
	if err != nil {
		return out, err
	}
	if !ok.GetAllowed() {
		return out, status.ErrNotFound
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.ReadFaultImage(ctx, &platform.ReadFaultImageRequest{FileId: file})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}

	if len(v.Content) == 0 || len(v.Content) > 2<<20 || v.Mime != "image/png" && v.Mime != "image/jpeg" {
		return out, status.ErrUnavailable
	}
	return types.OtaImageData{ContentBase64: base64.StdEncoding.EncodeToString(v.Content), Mime: v.Mime}, nil
}
