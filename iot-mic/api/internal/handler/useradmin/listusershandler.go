package useradmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/useradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListUsersHandler 核验 user.read 权限，分页查询账号。
func ListUsersHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.Query(s, "user.read", []string{"client", "keyword", "enabled", "page", "pageSize"}, func(ctx context.Context, actorID int64, req *types.UserAdminListRequest) (types.UserAdminListData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.UserAdminListData{}, status.ErrForbidden
		}
		return useradmin.NewListUsersLogic(ctx, s).ListUsers(actorID, req)
	})
}
