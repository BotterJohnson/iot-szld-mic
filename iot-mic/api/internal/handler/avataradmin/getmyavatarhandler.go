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

// GetMyAvatarHandler 核验 account.view 权限，读取本人头像。
func GetMyAvatarHandler(s *svc.ServiceContext) http.HandlerFunc {
	const action = "account.view"
	// 目标固定为会话本人，不允许通过外部参数指定。
	return admin.Protected(s, action, func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		if request.NoParameters(r) != nil {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		ctx := r.Context()
		data, err := avataradmin.GetMyAvatar(ctx, s, p.UserId)
		serveAvatar(ctx, w, data, err)
	})
}
