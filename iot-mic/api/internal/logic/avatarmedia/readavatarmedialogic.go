// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avatarmedia

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/avataradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
)

// ReadAvatarMedia 每次从身份服务解析当前绑定，换图或移除后旧链接不能再次访问存储。
func ReadAvatarMedia(ctx context.Context, s *svc.ServiceContext, req types.AvatarMediaRequest) (*platform.AvatarContent, error) {
	if !avatarkey.ValidToken(req.Token) {
		return nil, status.ErrNotFound
	}
	middleware.MarkDispatch(ctx, "identity")
	bound, err := s.Identity.ResolveAvatar(ctx, &identity.ResolveAvatarRequest{Token: req.Token})
	if err != nil {
		return nil, err
	}
	if bound == nil || !avatarkey.Valid(bound.Client, bound.TargetId, bound.ObjectKey) {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarIdentityReply, errtrace.Detail{})
		return nil, status.ErrUnavailable
	}
	middleware.MarkDispatch(ctx, "platform")
	// 只对原图 RPC 放宽接收上限，为最多 5 MiB 的图片留出消息开销。
	file, err := s.Platform.ReadAvatar(ctx, &platform.ReadAvatarRequest{Client: bound.Client, TargetId: bound.TargetId, ObjectKey: bound.ObjectKey}, grpc.MaxCallRecvMsgSize(6<<20))
	if err != nil {
		return nil, err
	}
	if file == nil || file.MediaType == "" || file.MediaType != avataradmin.ImageType(file.Content) {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarStorageReply, errtrace.Detail{})
		return nil, status.ErrUnavailable
	}
	return file, nil
}
