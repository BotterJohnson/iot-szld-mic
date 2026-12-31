// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package deviceadmin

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

	"github.com/zeromicro/go-zero/core/logx"
)

// ListDeviceOptionsLogic 在单次请求中关联人员授权和设备搜索。
type ListDeviceOptionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 搜索可授权设备
func NewListDeviceOptionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDeviceOptionsLogic {
	return &ListDeviceOptionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListDeviceOptions 原样保留每个角色的范围及字段，交设备服务逐台过滤。
func (l *ListDeviceOptionsLogic) ListDeviceOptions(actorID int64, req *types.DeviceAdminOptionsRequest) (types.DeviceAdminOptionsData, error) {
	var data types.DeviceAdminOptionsData
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 ||
		utf8.RuneCountInString(req.Keyword) > 128 || strings.ContainsRune(req.Keyword, 0) {
		return data, status.ErrBadRequest
	}
	middleware.MarkDispatch(l.ctx, "identity")
	grants, err := l.svcCtx.Identity.GetGrantScope(l.ctx, &identity.GetGrantScopeRequest{ActorId: actorID})
	if err != nil {
		return data, err
	}
	search := &device.SearchGrantDevicesRequest{Keyword: strings.TrimSpace(req.Keyword), Page: req.Page, PageSize: req.PageSize}
	for _, scope := range grants.GetScopes() {
		search.Scopes = append(search.Scopes, &device.GrantDeviceScope{
			All: scope.GetAll(), DeviceIds: scope.GetDeviceIds(), ReadableFields: scope.GetReadableFields(),
		})
	}
	middleware.MarkDispatch(l.ctx, "device")
	page, err := l.svcCtx.Device.SearchGrantDevices(l.ctx, search)
	if err != nil {
		return data, err
	}
	data.Total = page.GetTotal()
	data.Items = make([]types.DeviceAdminOption, 0, len(page.GetItems()))
	for _, item := range page.GetItems() {
		data.Items = append(data.Items, types.DeviceAdminOption{
			Id: strconv.FormatInt(item.Id, 10), DeviceNo: item.DeviceNo, Sn: item.Sn, Name: item.Name,
		})
	}
	return data, nil
}
