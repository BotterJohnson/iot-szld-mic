package platformsettings

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// query 只解析本动作的查询参数，使用会话提供的操作者。
func query[Req, Data any](s *svc.ServiceContext, action string, run func(context.Context, *svc.ServiceContext, int64, *Req) (Data, error), keys ...string) http.HandlerFunc {
	// 在服务端静态绑定查询权限和对应的 RPC。
	return admin.Query(s, action, keys, func(ctx context.Context, actor int64, req *Req) (Data, error) {
		return run(ctx, s, actor, req)
	})
}

// write 严格解析完整正文，路径主键和操作者不由正文指定。
func write[Req any](s *svc.ServiceContext, action, resource string, run func(context.Context, *svc.ServiceContext, int64, *Req) (types.SettingSaved, error)) http.HandlerFunc {
	// 成功后使用平台实际返回的主键补全操作审计。
	return admin.JSON(s, action, resource, func(ctx context.Context, actor int64, req *Req) (types.SettingSaved, error) {
		saved, err := run(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, saved.Id)
		}
		return saved, err
	})
}
