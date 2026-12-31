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

// UpdateUserHandler 核验 user.update 权限，更新账号和资料。
func UpdateUserHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.JSON(s, "user.update", "user", func(ctx context.Context, actorID int64, req *types.UserAdminUpdateRequest) (types.UserAdminWriteData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.UserAdminWriteData{}, status.ErrForbidden
		}
		if req.Client == "mini" {
			admin.Resource(ctx, "mini_user")
		}
		if req.Profile != nil && req.Profile.AvatarKey != "" {
			return types.UserAdminWriteData{}, status.ErrBadRequest
		}
		return useradmin.NewUpdateUserLogic(ctx, s).UpdateUser(actorID, req)
	})
}
