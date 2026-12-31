// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avataradmin

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/avataradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// RemoveUserAvatarHandler 核验 user.update 权限，移除指定账号头像。
func RemoveUserAvatarHandler(s *svc.ServiceContext) http.HandlerFunc {
	const action = "user.update"
	// 目标只能来自经过检查的路径和查询参数。
	return admin.Protected(s, action, func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		if request.NoBody(r) != nil {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		id, client, err := managedTarget(r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		ctx := operation(r, p, action, client, id)
		data, err := avataradmin.RemoveUserAvatar(ctx, s, p.UserId, id, client)
		finishChange(ctx, w, s, data, err)
	})
}
