package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CheckUpgradeGrantLogic 处理按放行人当前有效角色复核单机升级授权请求。
type CheckUpgradeGrantLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCheckUpgradeGrantLogic 绑定本次按放行人当前有效角色复核单机升级授权的依赖。
func NewCheckUpgradeGrantLogic(ctx context.Context, s *svc.ServiceContext) *CheckUpgradeGrantLogic {
	return &CheckUpgradeGrantLogic{ctx: ctx, svcCtx: s}
}

// CheckUpgradeGrant 按放行人当前有效角色复核单机升级授权。
func (l *CheckUpgradeGrantLogic) CheckUpgradeGrant(in *pb.CheckUpgradeGrantRequest) (*pb.CheckUpgradeGrantReply, error) {
	if in.GetActorId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "缺少放行人")
	}
	if l.svcCtx.DB == nil {
		return nil, status.Error(codes.Unavailable, "无法复核升级授权")
	}
	allowed, err := upgradeGrant(l.ctx, l.svcCtx.DB, in.ActorId, in.DeviceId)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "无法复核升级授权")
	}
	return &pb.CheckUpgradeGrantReply{Allowed: allowed}, nil
}

// upgradeGrant 只向身份库查询本次放行人的有效角色，不使用历史会话中的角色快照。
func upgradeGrant(ctx context.Context, q adminQuery, actor, device int64) (bool, error) {
	var allowed bool
	err := q.QueryRowContext(ctx, "SELECT identity.can_access_device('web',$1,'firmware.upgrade',$2)", actor, device).Scan(&allowed)
	return allowed, err
}
