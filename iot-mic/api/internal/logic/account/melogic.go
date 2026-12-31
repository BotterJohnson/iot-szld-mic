// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/avataradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// Profile 只复制允许在管理端展示的字段，长整型 ID 用十进制字符串避免浏览器丢失精度。
func Profile(ctx context.Context, s *svc.ServiceContext, p *identity.Profile) types.Profile {
	out := types.Profile{UserId: strconv.FormatInt(p.UserId, 10), Username: p.Username, DisplayName: p.DisplayName, Roles: append([]string{}, p.Roles...), Permissions: append([]string{}, p.Permissions...), Menus: make([]types.Menu, 0, len(p.Menus))}
	for _, m := range p.Menus {
		out.Menus = append(out.Menus, types.Menu{Code: m.Code, ParentCode: m.ParentCode, Title: m.Title, Kind: m.Kind, Route: m.Route, Icon: m.Icon, SortOrder: m.SortOrder})
	}
	if p.UserId <= 0 || !slices.Contains(p.Permissions, "account.view") {
		return out
	}
	// 头像是可选资料，不能耗尽登录或恢复会话的响应时间。读取失败时保留空链接。
	budget := 500 * time.Millisecond
	if deadline, ok := ctx.Deadline(); ok {
		budget = min(budget, time.Until(deadline)-100*time.Millisecond)
	}
	if budget <= 0 || ctx.Err() != nil {
		return out
	}
	avatarCtx, cancel := context.WithTimeout(errtrace.Begin(ctx), budget)
	defer cancel()
	if link, err := avataradmin.GetMyAvatar(avatarCtx, s, p.UserId); err == nil {
		out.AvatarUrl, out.AvatarExpiresAt = link.AvatarUrl, link.AvatarExpiresAt
	}
	return out
}
