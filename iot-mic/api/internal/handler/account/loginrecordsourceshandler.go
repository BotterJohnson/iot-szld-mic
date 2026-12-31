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

// 查看我的登录记录和脱敏来源
func LoginRecordSourcesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 使用本次身份核验确认的账号发起查询。
	return protected(svcCtx, "login_log.source", func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		data, err := account.NewLoginRecordSourcesLogic(r.Context(), svcCtx).LoginRecordSources(p.UserId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), data))
	})
}
