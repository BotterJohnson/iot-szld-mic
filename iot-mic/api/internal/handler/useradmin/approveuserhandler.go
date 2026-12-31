package useradmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/useradmin"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ApproveUserHandler 核验 user.approve 权限，审批并启用已获角色的 Web 账号。
func ApproveUserHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 操作者只取自已验证会话，入口只用于定位目标账号。
	return admin.JSON(s, "user.approve", "user", func(ctx context.Context, actorID int64, req *types.UserAdminApproveRequest) (types.UserAdminWriteData, error) {

		return useradmin.NewApproveUserLogic(ctx, s).ApproveUser(actorID, req)
	})
}
