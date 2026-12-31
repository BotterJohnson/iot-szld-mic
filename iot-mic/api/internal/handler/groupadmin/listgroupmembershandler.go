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

// ListGroupMembersHandler 查询用户组直属成员。
func ListGroupMembersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只传递从会话取得的操作者和经严格解析的请求。
	return admin.Query(svcCtx, "group.read", []string{"client"}, func(ctx context.Context, actorID int64, req *types.GroupAdminListGroupMembersRequest) (types.GroupAdminMembers, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.GroupAdminMembers{}, status.ErrForbidden
		}

		return groupadmin.NewListGroupMembersLogic(ctx, svcCtx).ListGroupMembers(actorID, req)

	})
}
