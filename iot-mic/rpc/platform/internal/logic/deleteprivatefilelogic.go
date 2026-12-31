package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// DeletePrivateFileLogic 负责标记删除并返回删除时间。
type DeletePrivateFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewDeletePrivateFileLogic 为本次文件请求绑定服务上下文。
func NewDeletePrivateFileLogic(ctx context.Context, s *svc.ServiceContext) *DeletePrivateFileLogic {
	return &DeletePrivateFileLogic{ctx: ctx, svcCtx: s}
}

// DeletePrivateFile 标记删除并返回删除时间。
func (l *DeletePrivateFileLogic) DeletePrivateFile(in *pb.PrivateFileTarget) (*pb.PrivateFileInfo, error) {
	if err := filesTarget(l.svcCtx, in); err != nil {
		return nil, err
	}
	// 软删除仅更新授权范围内的元数据，保留对象。
	return filesTx(l.ctx, l.svcCtx, false, func(store model.Files) (*pb.PrivateFileInfo, error) { return store.Delete(l.ctx, in) })
}
