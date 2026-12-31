package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListOtaTasksLogic 处理查询有权查看的升级任务请求。
type ListOtaTasksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListOtaTasksLogic 绑定本次查询有权查看的升级任务的依赖。
func NewListOtaTasksLogic(ctx context.Context, s *svc.ServiceContext) *ListOtaTasksLogic {
	return &ListOtaTasksLogic{ctx: ctx, svcCtx: s}
}

// ListOtaTasks 查询有权查看的升级任务。
func (l *ListOtaTasksLogic) ListOtaTasks(in *pb.OtaPage) (*pb.OtaTasks, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.ListOtaTasks)
}
