package devicequery

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// readScopes 逐次获取 device.read 授权，不能沿用授权管理页面的可选设备上限。
func readScopes(ctx context.Context, s *svc.ServiceContext, actorID int64) ([]*device.GrantDeviceScope, error) {
	middleware.MarkDispatch(ctx, "identity")
	reply, err := s.Identity.GetDeviceReadScope(ctx, &identity.GetDeviceReadScopeRequest{ActorId: actorID})
	if err != nil {
		return nil, err
	}
	if reply == nil {
		return nil, status.ErrUnavailable
	}
	scopes := make([]*device.GrantDeviceScope, 0, len(reply.Scopes))
	for _, role := range reply.Scopes {
		if role == nil {
			return nil, status.ErrUnavailable
		}
		// 字段权限仅在所属角色的设备范围内有效，传递前不能合并。
		scopes = append(scopes, &device.GrantDeviceScope{
			All: role.All, DeviceIds: role.DeviceIds, ReadableFields: role.ReadableFields,
		})
	}
	return scopes, nil
}

// ListDevices 将文本编号原样交给设备服务过滤，返回授权范围内的总数和当前页。
func ListDevices(ctx context.Context, s *svc.ServiceContext, actorID int64, req *types.DeviceListRequest) (types.DeviceListData, error) {
	out := types.DeviceListData{Items: []types.DeviceSummary{}}
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 ||
		utf8.RuneCountInString(req.Keyword) > 128 || strings.ContainsRune(req.Keyword, 0) {
		return out, status.ErrBadRequest
	}
	scopes, err := readScopes(ctx, s, actorID)
	if err != nil || len(scopes) == 0 {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	page, err := s.Device.ListDevices(ctx, &device.ListDevicesRequest{
		Scopes: scopes, Keyword: strings.TrimSpace(req.Keyword), Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return out, err
	}
	if page == nil || page.Total < int64(len(page.Items)) || len(page.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = page.Total
	for _, item := range page.Items {
		if item == nil {
			return out, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.DeviceSummary{
			Id: strconv.FormatInt(item.Id, 10), DeviceNo: item.DeviceNo, Sn: item.Sn, Name: item.Name,
		})
	}
	return out, nil
}
