package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/preview"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PreviewPermissionLogic 对预览操作者重新核权，并读取目标账号的有效授权。
type PreviewPermissionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewPreviewPermissionLogic 将请求上下文与本次预览绑定。
func NewPreviewPermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PreviewPermissionLogic {
	return &PreviewPermissionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// PreviewPermission 预览目标用户的实际权限和授权来源，不执行目标业务动作。
func (l *PreviewPermissionLogic) PreviewPermission(in *pb.PreviewPermissionRequest) (*pb.PreviewPermissionReply, error) {
	if in == nil || !preview.Validate(in.Client, in.Action, in.DeviceId, in.WriteFields) {
		return nil, status.Error(codes.InvalidArgument, "预览参数无效")
	}
	for _, code := range in.WriteFields {
		if !grantfields.Allowed(code, true) {
			return nil, status.Error(codes.InvalidArgument, "设备字段不可写")
		}
	}
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "permission.preview", in.Client); err != nil {
		return nil, err
	}
	out, err := previewPermission(l.ctx, l.svcCtx.DB, in)
	if err != nil {
		return nil, adminError(err)
	}
	return out, nil
}
