package rhythmmedia

import (
	"context"
	"encoding/base64"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"strconv"
	"strings"
)

// UploadRhythmMedia 上传律动媒体，不回传内部对象路径。
func UploadRhythmMedia(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmMediaUpload) (types.RhythmMediaSaved, error) {
	var out types.RhythmMediaSaved
	b, err := base64.StdEncoding.Strict().DecodeString(req.ContentBase64)
	if err != nil || len(b) == 0 || len(b) > 2<<20 || strings.TrimSpace(req.Name) == "" {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.StoreRhythmMedia(ctx, &platform.RhythmMediaUpload{ActorId: actor, Name: req.Name, Content: b})
	if err != nil {
		return out, err
	}
	if v == nil || v.Id <= 0 || v.Size != int64(len(b)) || !mediaType(v.Mime) || len(v.Sha256) != 64 {
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"file_id"}})
	return types.RhythmMediaSaved{Id: strconv.FormatInt(v.Id, 10), Size: v.Size, Mime: v.Mime, Sha256: v.Sha256}, nil
}

// mediaType 仅允许平台核验过的图片类型。
func mediaType(m string) bool {
	return m == "image/png" || m == "image/jpeg" || m == "image/gif"
}
