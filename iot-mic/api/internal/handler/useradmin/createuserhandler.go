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

// CreateUserHandler 核验 user.create 权限，创建禁用且无角色的账号。
func CreateUserHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.JSON(s, "user.create", "user", func(ctx context.Context, actorID int64, req *types.UserAdminCreateRequest) (types.UserAdminWriteData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.UserAdminWriteData{}, status.ErrForbidden
		}
		if req.Client == "mini" {
			admin.Resource(ctx, "mini_user")
		}
		if req.Profile != nil && req.Profile.AvatarKey != "" {
			return types.UserAdminWriteData{}, status.ErrBadRequest
		}
		data, err := useradmin.NewCreateUserLogic(ctx, s).CreateUser(actorID, req)
		if err == nil {
			admin.Target(ctx, data.Id)
		}
		return data, err
	})
}
