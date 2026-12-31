// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avataradmin

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// SetMyAvatar 上传或更换本人头像，身份服务按本人权限核验。
func SetMyAvatar(ctx context.Context, s *svc.ServiceContext, actor int64, load func() ([]byte, error)) (types.AvatarLinkData, error) {
	t := target{actor: actor, client: "web"}
	return t.upload(ctx, s, load)
}
