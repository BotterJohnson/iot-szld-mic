package platformnotices

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformnotices"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// CreatePlatformNoticeHandler 创建公告草稿。
func CreatePlatformNoticeHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.JSON(s, "platform_notice.write", "notice", func(ctx context.Context, actor int64, req *types.PlatformNoticeCreate) (types.PlatformNoticeSaved, error) {
		out, err := platformnotices.CreatePlatformNotice(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
