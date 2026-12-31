package platformnotices

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformnotices"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPlatformInboxHandler 读取本人消息。
func ListPlatformInboxHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.Query(s, "platform_inbox.read", []string{"unreadOnly", "page", "pageSize"}, func(ctx context.Context, actor int64, req *types.PlatformInboxQuery) (types.PlatformInboxList, error) {
		return platformnotices.ListPlatformInbox(ctx, s, actor, req)

	})
}
