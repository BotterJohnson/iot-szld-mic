package devicecatalog

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// query 使用目录读取权限，只允许型号额外按所属产品查询。
func query[Req, Data any](s *svc.ServiceContext, run func(context.Context, *svc.ServiceContext, *Req) (Data, error), extra ...string) http.HandlerFunc {
	keys := append([]string{"keyword", "enabled", "page", "pageSize"}, extra...)
	// 目录属于全局配置，读取动作由本次会话核验，不采信外部传入的设备范围。
	return admin.Query(s, "device_catalog.read", keys, func(ctx context.Context, _ int64, req *Req) (Data, error) {
		return run(ctx, s, req)
	})
}

// write 绑定写权限、固定资源和独立的强类型操作，复用统一审计。
func write[Req any](s *svc.ServiceContext, resource string, run func(context.Context, *svc.ServiceContext, *Req) (types.CatalogWriteData, error)) http.HandlerFunc {
	// 审计优先使用路径主键，新增成功后才从 RPC 结果补充主键。
	return admin.JSON(s, "device_catalog.write", resource, func(ctx context.Context, _ int64, req *Req) (types.CatalogWriteData, error) {
		result, err := run(ctx, s, req)
		if err == nil {
			admin.Target(ctx, result.Id)
		}
		return result, err
	})
}
