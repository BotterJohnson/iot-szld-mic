// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"

	"github.com/zeromicro/go-zero/core/logx"
)

// LoginRecordsLogic 查询当前账号的基础记录。
type LoginRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看我的登录记录
func NewLoginRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginRecordsLogic {
	return &LoginRecordsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// LoginRecords 即使下游多返回来源，也只复制时间和结果。
func (l *LoginRecordsLogic) LoginRecords(id int64) (types.LoginRecordsData, error) {
	middleware.MarkDispatch(l.ctx, "platform")
	res, err := l.svcCtx.Platform.RecentLogins(l.ctx, &platform.RecentLoginsRequest{UserId: id, IncludeSource: false})
	if err != nil {
		return types.LoginRecordsData{}, err
	}
	out := types.LoginRecordsData{Items: make([]types.LoginRecord, 0, len(res.Items))}
	for _, row := range res.Items {
		out.Items = append(out.Items, types.LoginRecord{OccurredAt: row.OccurredAt, Result: row.Result})
	}
	return out, nil
}
