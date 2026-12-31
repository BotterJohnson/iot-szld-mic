package platformfiles

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// IssuePrivateFileLink 签发仅限当前用户的短期下载链接。
func IssuePrivateFileLink(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PrivateFileTarget) (types.PrivateFileLink, error) {
	var out types.PrivateFileLink
	in, err := target(ctx, actor, req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "platform")
	link, err := s.Platform.IssuePrivateFileLink(ctx, in)
	if err != nil {
		return out, err
	}
	if !fileTicket.MatchString(link.GetTicket()) || link.ExpiresAt <= time.Now().Unix() {
		return out, status.ErrUnavailable
	}
	return types.PrivateFileLink{Url: "/api/v1/platform/files/" + req.Id + "/content/" + link.Ticket, ExpiresAt: link.ExpiresAt}, nil
}
