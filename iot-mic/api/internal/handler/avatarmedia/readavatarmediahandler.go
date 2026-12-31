// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avatarmedia

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/avatarmedia"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

// ReadAvatarMediaHandler 为浏览器提供单张原图，仅接受规范令牌路径。
func ReadAvatarMediaHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 禁止缓存撤销前的内容，错误同样不得缓存或传播链接。
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		req := types.AvatarMediaRequest{Token: pathvar.Vars(r)["token"]}
		// 路由器会规范化路径，这里还要拒绝编码别名、额外斜杠和空查询。
		if r.URL.EscapedPath() != "/media/avatars/"+req.Token || r.URL.ForceQuery || request.NoParameters(r) != nil {
			httpx.ErrorCtx(r.Context(), w, status.ErrNotFound)
			return
		}
		file, err := avatarmedia.ReadAvatarMedia(r.Context(), svcCtx, req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		w.Header().Set("Content-Type", file.MediaType)
		// 已开始传图后不追加 JSON 错误，防止混入二进制响应。
		_, _ = w.Write(file.Content)
	}
}
