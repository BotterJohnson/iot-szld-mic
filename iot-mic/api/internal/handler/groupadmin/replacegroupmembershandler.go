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

// ReplaceGroupMembersHandler 全量替换用户组成员。
func ReplaceGroupMembersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只传递从会话取得的操作者和经严格解析的请求。
	return admin.JSON(svcCtx, "group.members", "group", func(ctx context.Context, actorID int64, req *types.GroupAdminReplaceGroupMembersRequest) (types.GroupAdminResult, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.GroupAdminResult{}, status.ErrForbidden
		}

		return groupadmin.NewReplaceGroupMembersLogic(ctx, svcCtx).ReplaceGroupMembers(actorID, req)

	})
}
