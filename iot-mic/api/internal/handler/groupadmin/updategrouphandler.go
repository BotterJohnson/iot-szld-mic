// Code scaffolded by goctl. Safe to edit.

package groupadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/groupadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// UpdateGroupHandler 修改用户组和父级。
func UpdateGroupHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只传递从会话取得的操作者和经严格解析的请求。
	return admin.JSON(svcCtx, "group.update", "group", func(ctx context.Context, actorID int64, req *types.GroupAdminUpdateGroupRequest) (types.GroupAdminResult, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.GroupAdminResult{}, status.ErrForbidden
		}

		return groupadmin.NewUpdateGroupLogic(ctx, svcCtx).UpdateGroup(actorID, req)

	})
}
