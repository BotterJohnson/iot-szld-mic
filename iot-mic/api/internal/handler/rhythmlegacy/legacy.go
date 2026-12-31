package rhythmlegacy

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// query 限定允许的查询参数，操作者来自经过认证的 Web 会话。
func query[Req, Data any](s *svc.ServiceContext, run func(context.Context, *svc.ServiceContext, int64, *Req) (Data, error), extra ...string) http.HandlerFunc {
	keys := append([]string{"keyword", "page", "pageSize", "enabled"}, extra...)
	// 列表查询不接受可由前端替换的身份字段。
	return admin.Query(s, "rhythm_legacy.read", keys, func(ctx context.Context, actor int64, req *Req) (Data, error) {
		return run(ctx, s, actor, req)
	})
}

// write 对全部维护接口应用严格解码、固定权限和平台审计。
func write[Req any](s *svc.ServiceContext, resource string, run func(context.Context, *svc.ServiceContext, int64, *Req) (types.LegacySaved, error)) http.HandlerFunc {
	// 修改以路由主键为准，新增成功后从 RPC 补全目标编号。
	return admin.JSON(s, "rhythm_legacy.write", resource, func(ctx context.Context, actor int64, req *Req) (types.LegacySaved, error) {
		result, err := run(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, result.Id)
		}
		return result, err
	})
}
