package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetDeviceReadScopeLogic 读取本次设备列表或详情请求的有效授权。
type GetDeviceReadScopeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetDeviceReadScopeLogic 绑定当前请求上下文和身份存储。
func NewGetDeviceReadScopeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDeviceReadScopeLogic {
	return &GetDeviceReadScopeLogic{ctx: ctx, svcCtx: svcCtx}
}

// GetDeviceReadScope 在同一数据库快照中复核当前 Web 操作者的动作、设备范围及字段。
func (l *GetDeviceReadScopeLogic) GetDeviceReadScope(in *pb.GetDeviceReadScopeRequest) (*pb.GetGrantScopeReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少设备查询授权请求")
	}
	if l.svcCtx == nil || l.svcCtx.DB == nil {
		return nil, status.Error(codes.Unavailable, "设备查询授权暂不可用")
	}
	roles, err := actorGrants(l.ctx, l.svcCtx.DB, in.ActorId)
	if err != nil {
		return nil, adminError(err)
	}
	return roles.deviceReadScope()
}

// deviceReadScope 动作已撤销时拒绝请求，保留动作但无可见设备时返回空范围。
// 完整管理员可以维护授权，同样需要显式取得设备查询动作和设备范围。
func (a grantSet) deviceReadScope() (*pb.GetGrantScopeReply, error) {
	if !a.has("device.read") {
		return nil, status.Error(codes.PermissionDenied, "无设备查询权限")
	}
	return &pb.GetGrantScopeReply{Scopes: a.scopesFor("device.read")}, nil
}
