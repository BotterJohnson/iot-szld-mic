package platformnotices

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// MarkPlatformNoticeRead 登记本人首次阅读。
func MarkPlatformNoticeRead(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformInboxTarget) (types.PlatformFirstRead, error) {
	var out types.PlatformFirstRead
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in := &platform.PlatformInboxTarget{ActorId: actor, Id: &id, Client: "web"}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.MarkPlatformNoticeRead(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Id != id || data.ReadAtMs <= 0 {
		return out, status.ErrUnavailable
	}
	if data.Created {
		middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"read_at"}})
	}
	return types.PlatformFirstRead{Id: req.Id, ReadAtMs: data.ReadAtMs, Created: data.Created}, nil
}
