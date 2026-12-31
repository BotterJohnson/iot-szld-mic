package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCheckLogic 绑定本次探活的请求上下文。
func NewCheckLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckLogic {
	return &CheckLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Check 验证integration服务能接收并处理 RPC，暂不依赖数据库。
func (l *CheckLogic) Check(in *pb.CheckRequest) (*pb.CheckResponse, error) {
	l.Info("RPC 可用")
	return &pb.CheckResponse{Ready: true}, nil
}
