// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"net"
	"net/http"
	"regexp"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 换图时只接受身份服务签发的编号格式，禁止把任意查询值交给下游。
var challengeFormat = regexp.MustCompile("^[0-9a-f]{32}$")

// 获取点选验证图
func CaptchaHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 取图与登录共用来源保护，禁止缓存一次性图形。
	return sameOrigin(svcCtx.Config.Mode, func(w http.ResponseWriter, r *http.Request) {
		purpose, _, err := request.QueryString(r, "purpose")
		if err != nil || (purpose != "login" && purpose != "register") {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		previous, _, err := request.QueryString(r, "previousId")
		if err != nil || previous != "" && !challengeFormat.MatchString(previous) {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		req := types.CaptchaRequest{Purpose: purpose, PreviousId: previous}
		data, err := auth.NewCaptchaLogic(r.Context(), svcCtx).Captcha(&req, ip)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), data))
	})
}
