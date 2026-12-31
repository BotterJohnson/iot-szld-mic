package rhythmexecute

import (
	"context"
	"regexp"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

var requestKey = regexp.MustCompile(`^[a-zA-Z0-9_:.\-]{1,100}$`)

// SendRhythmLevel 绑定请求号、版本与档位，只分派一次，不以受理替代设备应答。
func SendRhythmLevel(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmSendRequest) (types.RhythmCommand, error) {
	var empty types.RhythmCommand
	access, err := grant(ctx, actor, req.Id)
	if err != nil {
		return empty, err
	}
	version, err := request.ParseID(req.VersionId)
	if err != nil {
		return empty, err
	}
	level, err := request.ParseID(req.LevelId)
	if err != nil || !requestKey.MatchString(req.RequestId) {
		return empty, status.ErrBadRequest
	}
	in := &rhythm.RhythmSendRequest{Access: access, DataVersion: req.DataVersion, VersionId: &version, LevelId: &level, RequestId: req.RequestId}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.SendRhythmLevel(ctx, in)
	if err != nil {
		return empty, err
	}
	if v.GetRequestId() != req.RequestId || !validProtocol(v.GetProtocol()) {
		return empty, status.ErrUnavailable
	}
	switch v.Status {
	case "queued", "sent", "ack", "timeout", "failed":
		middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"command"}})
	default:
		return empty, status.ErrUnavailable
	}
	return types.RhythmCommand{Id: strconv.FormatInt(v.Id, 10), RequestId: v.RequestId, Status: v.Status, Protocol: v.Protocol}, nil
}
