// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package platform

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PlatformHealthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 检查平台公共能力服务
func NewPlatformHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlatformHealthLogic {
	return &PlatformHealthLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 返回本次探活结果，错误统一由网关转换为 HTTP 响应。
func (l *PlatformHealthLogic) PlatformHealth() (resp *types.InternalStatus, err error) {
	return status.Internal(l.ctx, l.svcCtx.CheckPlatform(l.ctx))
}
