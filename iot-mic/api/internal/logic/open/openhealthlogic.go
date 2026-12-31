// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package open

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OpenHealthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 检查开放平台可用性
func NewOpenHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenHealthLogic {
	return &OpenHealthLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 返回本次探活结果，错误统一由网关转换为 HTTP 响应。
func (l *OpenHealthLogic) OpenHealth() (resp *types.OpenStatus, err error) {
	return status.Public(l.ctx, l.svcCtx.CheckIntegration(l.ctx))
}
