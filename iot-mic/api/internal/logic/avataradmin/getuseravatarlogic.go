// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package avataradmin

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetUserAvatar 读取指定账号头像，身份服务按指定账号的管理权限核验。
func GetUserAvatar(ctx context.Context, s *svc.ServiceContext, actor, id int64, client string) (types.AvatarLinkData, error) {
	t := target{actor: actor, id: &id, client: client}
	return t.read(ctx, s)
}
