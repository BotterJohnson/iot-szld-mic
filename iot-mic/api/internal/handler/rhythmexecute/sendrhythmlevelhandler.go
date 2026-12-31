package rhythmexecute

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmexecute"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// SendRhythmLevelHandler 单独核验下发权限，使用路径中的设备主键登记操作审计。
func SendRhythmLevelHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只有版本、档位和请求号来自正文，实际参数由服务端决定。
	return admin.JSON(s, "rhythm_device.send", "device", func(ctx context.Context, actor int64, req *types.RhythmSendRequest) (types.RhythmCommand, error) {
		return rhythmexecute.SendRhythmLevel(ctx, s, actor, req)
	})
}
