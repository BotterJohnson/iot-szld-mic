package useradmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/useradmin"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ResetUserPasswordHandler 核验 user.reset_password 权限，重置 Web 账号密码。
func ResetUserPasswordHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.JSON(s, "user.reset_password", "user", func(ctx context.Context, actorID int64, req *types.UserAdminResetRequest) (types.UserAdminWriteData, error) {

		return useradmin.NewResetUserPasswordLogic(ctx, s).ResetUserPassword(actorID, req)
	})
}
