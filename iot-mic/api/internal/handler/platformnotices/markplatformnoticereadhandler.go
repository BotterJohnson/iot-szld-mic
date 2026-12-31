package platformnotices

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformnotices"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// MarkPlatformNoticeReadHandler 登记本人首次阅读。
func MarkPlatformNoticeReadHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.JSON(s, "platform_inbox.mark", "notice_read", func(ctx context.Context, actor int64, req *types.PlatformInboxTarget) (types.PlatformFirstRead, error) {
		out, err := platformnotices.MarkPlatformNoticeRead(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
