// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/account"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 读取我的账号与权限
func MeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 身份服务本次核验已返回最新资料，无需重复查询。
	return protected(svcCtx, sessionRead, func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		w.Header().Set("Cache-Control", "private, no-store")
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), account.Profile(r.Context(), svcCtx, p)))
	})
}
