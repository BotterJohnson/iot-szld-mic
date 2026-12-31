// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package deviceadmin

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListFieldOptionsLogic 查询设备服务提供的可授权字段。
type ListFieldOptionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 读取可授权字段目录
func NewListFieldOptionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFieldOptionsLogic {
	return &ListFieldOptionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListFieldOptions 仅返回字段说明，不读取实际设备的业务值。
func (l *ListFieldOptionsLogic) ListFieldOptions() (types.DeviceAdminFieldsData, error) {
	var data types.DeviceAdminFieldsData
	middleware.MarkDispatch(l.ctx, "device")
	catalog, err := l.svcCtx.Device.ValidateGrantTargets(l.ctx, &device.ValidateGrantTargetsRequest{})
	if err != nil {
		return data, err
	}
	if !catalog.GetValid() || len(catalog.GetFields()) == 0 {
		return data, status.ErrUnavailable
	}
	for _, field := range catalog.Fields {
		data.Items = append(data.Items, types.DeviceAdminFieldOption{Code: field.Code, Name: field.Name, Writable: field.Writable})
	}
	return data, nil
}
