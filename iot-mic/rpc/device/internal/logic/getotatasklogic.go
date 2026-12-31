package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetOtaTaskLogic 处理查看传输进度和心跳证据请求。
type GetOtaTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetOtaTaskLogic 绑定本次查看传输进度和心跳证据的依赖。
func NewGetOtaTaskLogic(ctx context.Context, s *svc.ServiceContext) *GetOtaTaskLogic {
	return &GetOtaTaskLogic{ctx: ctx, svcCtx: s}
}

// GetOtaTask 查看传输进度和心跳证据。
func (l *GetOtaTaskLogic) GetOtaTask(in *pb.OtaTaskQuery) (*pb.OtaTaskView, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.GetOtaTask)
}
