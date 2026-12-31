package rhythmreleases

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmreleases"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// SelectRhythmReleaseHandler 按客户端版本预览已发布目录。
func SelectRhythmReleaseHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 版本空串与缺失等价，仍拒绝重复参数、未知查询和请求正文。
	return admin.Protected(s, "rhythm.read", func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		version, present, err := request.QueryString(r, "dataVersion")
		if n := len(r.URL.Query()); err != nil || n > 1 || n == 1 && !present {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		data, err := rhythmreleases.SelectRhythmRelease(r.Context(), s, p.UserId, &types.RhythmSelectionQuery{DataVersion: version})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), data))
	})
}
