// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package grantadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/grantadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// 读取角色字段授权
func GetRoleFieldsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 在调用目标服务前检查目标端和额外授权。
	return admin.Query(svcCtx, "field_scope.read", []string{"client"}, func(ctx context.Context, actorID int64, req *types.GrantAdminRoleRequest) (types.GrantAdminFieldsData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.GrantAdminFieldsData{}, status.ErrForbidden
		}
		return grantadmin.NewGetRoleFieldsLogic(ctx, svcCtx).GetRoleFields(actorID, req)
	})
}
