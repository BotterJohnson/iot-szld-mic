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

// GetUserHandler 核验 user.read 权限，读取管理端账号详情及资料。
func GetUserHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.Query(s, "user.read", []string{"client"}, func(ctx context.Context, actorID int64, req *types.UserAdminGetRequest) (types.UserAdminDetailData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.UserAdminDetailData{}, status.ErrForbidden
		}
		return useradmin.NewGetUserLogic(ctx, s).GetUser(actorID, req)
	})
}
