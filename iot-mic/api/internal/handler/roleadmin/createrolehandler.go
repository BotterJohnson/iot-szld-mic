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

// 创建角色，设备范围默认为 none
func CreateRoleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只使用本次验证通过的操作者编号，路径和正文按契约分别解析。
	return admin.JSON(svcCtx, "role.create", "role", func(ctx context.Context, actorID int64, req *types.RoleAdminCreateRequest) (types.RoleAdminResult, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.RoleAdminResult{}, status.ErrForbidden
		}
		data, err := roleadmin.NewCreateRoleLogic(ctx, svcCtx).CreateRole(actorID, req)
		if err == nil {
			admin.Target(ctx, data.Id)
		}
		return data, err
	})
}
