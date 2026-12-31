// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avataradmin

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/avataradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// SetMyAvatarHandler 核验 account.view 权限，上传或更换本人头像。
func SetMyAvatarHandler(s *svc.ServiceContext) http.HandlerFunc {
	const action = "account.view"
	// 目标固定为会话本人，不允许通过外部参数指定。
	return admin.Protected(s, action, func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		if r.URL.RawQuery != "" {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		ctx := operation(r, p, action, "web", p.UserId)
		// 身份服务确认目标可写之后才读取文件。
		load := func() ([]byte, error) { return uploadFile(r) }
		data, err := avataradmin.SetMyAvatar(ctx, s, p.UserId, load)
		finishChange(ctx, w, s, data, err)
	})
}
