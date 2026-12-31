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

// SetUserStatusHandler 核验 user.status 权限，启用或停用账号。
func SetUserStatusHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.JSON(s, "user.status", "user", func(ctx context.Context, actorID int64, req *types.UserAdminStatusRequest) (types.UserAdminWriteData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.UserAdminWriteData{}, status.ErrForbidden
		}
		if req.Client == "mini" {
			admin.Resource(ctx, "mini_user")
		}
		return useradmin.NewSetUserStatusLogic(ctx, s).SetUserStatus(actorID, req)
	})
}
