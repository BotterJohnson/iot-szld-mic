package platformfiles

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// DownloadPrivateFile 校验链接并回读私有文件。
func DownloadPrivateFile(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PrivateFileDownload) (types.PrivateFileContent, error) {
	var out types.PrivateFileContent
	in, err := target(ctx, actor, req.Id)
	if err != nil {
		return out, err
	}
	if !fileTicket.MatchString(req.Ticket) {
		return out, status.ErrForbidden
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.DownloadPrivateFile(ctx, &platform.PrivateFileDownload{ActorId: actor, AllUploaders: in.AllUploaders, Id: in.Id, Ticket: req.Ticket})
	if err != nil {
		return out, err
	}
	if len(v.GetContent()) == 0 || len(v.Content) > 2<<20 || v.Sha256 != fmt.Sprintf("%x", sha256.Sum256(v.Content)) {
		return out, status.ErrUnavailable
	}
	return types.PrivateFileContent{Name: v.Name, Mime: v.Mime, Sha256: v.Sha256, ContentBase64: base64.StdEncoding.EncodeToString(v.Content)}, nil
}
