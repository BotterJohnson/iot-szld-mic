// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package rhythm

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RhythmHealthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 检查律动与处方服务
func NewRhythmHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RhythmHealthLogic {
	return &RhythmHealthLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 返回本次探活结果，错误统一由网关转换为 HTTP 响应。
func (l *RhythmHealthLogic) RhythmHealth() (resp *types.InternalStatus, err error) {
	return status.Internal(l.ctx, l.svcCtx.CheckRhythm(l.ctx))
}
