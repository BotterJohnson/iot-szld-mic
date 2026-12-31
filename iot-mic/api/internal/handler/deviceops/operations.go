// Package deviceops 按设备运维动作绑定身份核验、参数和操作审计。
package deviceops

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// operation 每次调用获取当前动作对应的设备范围与字段权限。
type operation[Req, Data any] func(context.Context, *svc.ServiceContext, *device.DeviceAccess, *Req) (Data, error)

// query 拒绝未声明的查询参数，并传递当前已核验的授权。
func query[Req, Data any](s *svc.ServiceContext, action string, run operation[Req, Data], keys ...string) http.HandlerFunc {
	// 本次鉴权结果只用于当前请求。
	return admin.Query(s, action, keys, func(ctx context.Context, _ int64, req *Req) (Data, error) {
		return run(ctx, s, admin.DeviceAccess(ctx), req)
	})
}

// write 固定审计路径中的设备主键，故障编号与文件编号不能覆盖审计目标。
func write[Req, Data any](s *svc.ServiceContext, action string, run operation[Req, Data]) http.HandlerFunc {
	// 只接受严格契约中的正文，不从用户入参获取操作者与权限。
	return admin.JSON(s, action, "device", func(ctx context.Context, _ int64, req *Req) (Data, error) {
		return run(ctx, s, admin.DeviceAccess(ctx), req)
	})
}
