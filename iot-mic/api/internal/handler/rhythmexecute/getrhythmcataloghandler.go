package rhythmexecute

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmexecute"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

// GetRhythmCatalogHandler 只授予本次查询设备可用目录的权限。
func GetRhythmCatalogHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 空版本按默认版处理，拒绝未知参数、重复参数和请求正文。
	return admin.Protected(s, "rhythm_device.read", func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		version, present, err := request.QueryString(r, "dataVersion")
		if n := len(r.URL.Query()); err != nil || n > 1 || n == 1 && !present {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		in := &types.RhythmCatalogQuery{Id: pathvar.Vars(r)["id"], DataVersion: version}
		data, err := rhythmexecute.GetRhythmCatalog(r.Context(), s, p.UserId, in)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), data))
	})
}
