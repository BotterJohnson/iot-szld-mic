package useradmin

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// ListUsersLogic 分页查询账号。
type ListUsersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListUsersLogic 绑定当前请求和身份服务客户端。
func NewListUsersLogic(ctx context.Context, s *svc.ServiceContext) *ListUsersLogic {
	return &ListUsersLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// ListUsers 分页查询账号，只传递契约中声明的业务字段。
func (l *ListUsersLogic) ListUsers(actorID int64, req *types.UserAdminListRequest) (types.UserAdminListData, error) {
	var out types.UserAdminListData
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListUsers(l.ctx, &identity.UserAdminListRequest{ActorId: actorID, Client: req.Client, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.UserAdminItem, 0, len(reply.Items))
	for _, u := range reply.Items {
		if u == nil || u.Client != req.Client {
			return types.UserAdminListData{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, userItem(u))
	}
	return out, nil
}
