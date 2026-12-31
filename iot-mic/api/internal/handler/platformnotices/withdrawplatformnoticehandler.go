package platformnotices

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformnotices"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// WithdrawPlatformNoticeHandler 撤回公告。
func WithdrawPlatformNoticeHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.JSON(s, "platform_notice.publish", "notice", func(ctx context.Context, actor int64, req *types.PlatformNoticeTarget) (types.PlatformNoticeSaved, error) {
		out, err := platformnotices.WithdrawPlatformNotice(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
