// Package avataradmin 在身份服务核准目标后，按平台生成的对象键读写头像。
package avataradmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// MaxFileSize 限定单张图片的字节数，不含表单开销。
const MaxFileSize = 5 << 20

// target 区分本人和管理员指定的账号，显式零值不能解释成本人。
type target struct {
	actor  int64
	id     *int64
	client string
}

// accountID 为平台解析实际账号编号，身份服务仍按原始可选目标复核权限。
func (t target) accountID() int64 {
	if t.id == nil {
		return t.actor
	}
	return *t.id
}

// lookup 在请求存储前核对账号、权限及管理范围，写入预检不需要返回旧头像。
func (t target) lookup(ctx context.Context, s *svc.ServiceContext, update bool) (*identity.AvatarReply, error) {
	middleware.MarkDispatch(ctx, "identity")
	reply, err := s.Identity.GetAvatar(ctx, &identity.GetAvatarRequest{ActorId: t.actor, TargetId: t.id, Client: t.client, ForUpdate: update})
	if err != nil {
		return nil, err
	}
	if reply == nil {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarIdentityReply, errtrace.Detail{})
		return nil, status.ErrUnavailable
	}
	return reply, nil
}

// ImageType 按文件内容筛除非图片，不信任文件名或声明的类型。平台另行完整解码并校验像素数。
func ImageType(content []byte) string {
	if len(content) == 0 || len(content) > MaxFileSize {
		return ""
	}
	switch media := http.DetectContentType(content); media {
	case "image/png", "image/jpeg", "image/webp":
		return media
	default:
		return ""
	}
}

// read 按受权目标核验当前头像，旧图没有公开地址时只告知已设置，不能自动公开。
func (t target) read(ctx context.Context, s *svc.ServiceContext) (types.AvatarLinkData, error) {
	reply, err := t.lookup(ctx, s, false)
	if err != nil {
		return types.AvatarLinkData{}, err
	}
	if !avatarkey.Valid(t.client, t.accountID(), reply.ObjectKey) {
		return types.AvatarLinkData{}, status.ErrNotFound
	}
	if reply.AvatarUrl == "" {
		return types.AvatarLinkData{HasAvatar: true}, nil
	}
	return avatarLink(ctx, reply.AvatarUrl)
}

// avatarLink 只向浏览器返回身份服务已绑定且符合公开地址配置的长期链接。
func avatarLink(ctx context.Context, raw string) (types.AvatarLinkData, error) {
	if _, err := avatarkey.Token(raw); err != nil {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarIdentityReply, errtrace.Detail{})
		return types.AvatarLinkData{}, status.ErrUnavailable
	}
	return types.AvatarLinkData{HasAvatar: true, AvatarUrl: raw}, nil
}

// upload 预检成功后才读取表单，存储失败不更改原绑定，写入结果不明确时不自动重试。
func (t target) upload(ctx context.Context, s *svc.ServiceContext, load func() ([]byte, error)) (types.AvatarLinkData, error) {
	var out types.AvatarLinkData
	if _, err := t.lookup(ctx, s, true); err != nil {
		return out, err
	}
	content, err := load()
	if err != nil {
		return out, err
	}
	if ImageType(content) == "" {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarFormat, errtrace.Detail{ContentBytes: int64(len(content))})
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	file, err := s.Platform.StoreAvatar(ctx, &platform.StoreAvatarRequest{ActorId: t.actor, TargetId: t.accountID(), Client: t.client, Content: content})
	if err != nil {
		return out, err
	}
	if !avatarkey.Valid(t.client, t.accountID(), file.GetObjectKey()) {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarStorageReply, errtrace.Detail{})
		return out, status.ErrUnavailable
	}
	// 身份服务在绑定时生成新地址，网关不得自行拼接或接收外部地址。
	middleware.MarkDispatch(ctx, "identity")
	reply, err := s.Identity.SetAvatar(ctx, &identity.SetAvatarRequest{ActorId: t.actor, TargetId: t.id, Client: t.client, ObjectKey: file.ObjectKey})
	if err != nil {
		return out, err
	}
	if reply.GetObjectKey() != file.ObjectKey {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarIdentityReply, errtrace.Detail{})
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(ctx, reply.GetChange())
	return avatarLink(ctx, reply.AvatarUrl)
}

// remove 只解除身份资料中的绑定，不直接删除存储对象。
func (t target) remove(ctx context.Context, s *svc.ServiceContext) (types.AvatarData, error) {
	var out types.AvatarData
	middleware.MarkDispatch(ctx, "identity")
	reply, err := s.Identity.RemoveAvatar(ctx, &identity.RemoveAvatarRequest{ActorId: t.actor, TargetId: t.id, Client: t.client})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.ObjectKey != "" || reply.AvatarUrl != "" {
		errtrace.RecordFailure(ctx, errtrace.GatewayAvatarIdentityReply, errtrace.Detail{})
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(ctx, reply.GetChange())
	return out, nil
}
