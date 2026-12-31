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

// 查询用户的直接角色和各组授权来源
func ListUserRolesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只使用本次验证通过的操作者编号，路径和正文按契约分别解析。
	return admin.Query(svcCtx, "role.read", []string{"client"}, func(ctx context.Context, actorID int64, req *types.RoleAdminTargetRequest) (types.RoleAdminBindings, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.RoleAdminBindings{}, status.ErrForbidden
		}
		return roleadmin.NewListUserRolesLogic(ctx, svcCtx).ListUserRoles(actorID, req)
	})
}
