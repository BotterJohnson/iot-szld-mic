package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListOtaTasks 查询有权查看的升级任务。
func ListOtaTasks(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaPage) (types.OtaTasks, error) {
	var out types.OtaTasks
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.ListOtaTasks(ctx, &device.OtaPage{Access: access, Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}

	if v.Total < 0 || len(v.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = v.Total
	out.Items = make([]types.OtaTaskSummary, 0, len(v.Items))
	for _, x := range v.Items {
		if x == nil {
			return out, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.OtaTaskSummary{Id: decimal(x.Id), Version: x.Version, Status: x.Status, Total: x.Total, PendingReview: x.PendingReview, CreatedAt: x.CreatedAt})
	}
	return out, nil
}
