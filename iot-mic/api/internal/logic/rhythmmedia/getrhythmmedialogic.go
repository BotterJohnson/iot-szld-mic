package rhythmmedia

import (
	"context"
	"encoding/base64"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// GetRhythmMedia 读取律动媒体，不回传内部对象路径。
func GetRhythmMedia(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmMediaTarget) (types.RhythmMediaContent, error) {
	var out types.RhythmMediaContent
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.ReadRhythmMedia(ctx, &platform.RhythmMediaTarget{FileId: &id})
	if err != nil {
		return out, err
	}
	if v == nil || !mediaType(v.Mime) || len(v.Content) == 0 || len(v.Content) > 2<<20 {
		return out, status.ErrUnavailable
	}
	return types.RhythmMediaContent{Mime: v.Mime, ContentBase64: base64.StdEncoding.EncodeToString(v.Content)}, nil
}
