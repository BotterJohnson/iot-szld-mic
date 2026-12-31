// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package gateway

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 检查全部下游服务
func NewReadyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadyLogic {
	return &ReadyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 返回本次探活结果，错误统一由网关转换为 HTTP 响应。
func (l *ReadyLogic) Ready() (resp *types.InternalStatus, err error) {
	return status.Internal(l.ctx, l.svcCtx.AllReady(l.ctx))
}
