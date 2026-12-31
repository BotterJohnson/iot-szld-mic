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

// LoginRecordSourcesLogic 查询当前账号的含脱敏来源的记录。
type LoginRecordSourcesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看我的登录记录和脱敏来源
func NewLoginRecordSourcesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginRecordSourcesLogic {
	return &LoginRecordSourcesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// LoginRecordSources 仅在通过来源权限检查后才向平台请求脱敏网段。
func (l *LoginRecordSourcesLogic) LoginRecordSources(id int64) (types.LoginRecordSourcesData, error) {
	middleware.MarkDispatch(l.ctx, "platform")
	res, err := l.svcCtx.Platform.RecentLogins(l.ctx, &platform.RecentLoginsRequest{UserId: id, IncludeSource: true})
	if err != nil {
		return types.LoginRecordSourcesData{}, err
	}
	out := types.LoginRecordSourcesData{Items: make([]types.LoginRecordWithSource, 0, len(res.Items))}
	for _, row := range res.Items {
		out.Items = append(out.Items, types.LoginRecordWithSource{OccurredAt: row.OccurredAt, Result: row.Result, SourceNetwork: row.SourceNetwork})
	}
	return out, nil
}
