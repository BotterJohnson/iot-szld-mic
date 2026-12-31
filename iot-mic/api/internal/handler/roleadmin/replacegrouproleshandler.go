// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package roleadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/roleadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// 全量替换组角色，保留用户直授
func ReplaceGroupRolesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只使用本次验证通过的操作者编号，路径和正文按契约分别解析。
	return admin.JSON(svcCtx, "role.assign", "group", func(ctx context.Context, actorID int64, req *types.RoleAdminReplaceRequest) (types.RoleAdminResult, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.RoleAdminResult{}, status.ErrForbidden
		}
		return roleadmin.NewReplaceGroupRolesLogic(ctx, svcCtx).ReplaceGroupRoles(actorID, req)
	})
}
