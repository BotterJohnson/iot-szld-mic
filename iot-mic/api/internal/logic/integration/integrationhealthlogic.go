// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package integration

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type IntegrationHealthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 检查外部集成服务
func NewIntegrationHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IntegrationHealthLogic {
	return &IntegrationHealthLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 返回本次探活结果，错误统一由网关转换为 HTTP 响应。
func (l *IntegrationHealthLogic) IntegrationHealth() (resp *types.InternalStatus, err error) {
	return status.Internal(l.ctx, l.svcCtx.CheckIntegration(l.ctx))
}
