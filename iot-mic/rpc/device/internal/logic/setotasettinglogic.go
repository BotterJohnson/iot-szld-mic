package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetOtaSettingLogic 处理设置升级偏好请求。
type SetOtaSettingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetOtaSettingLogic 绑定本次设置升级偏好的依赖。
func NewSetOtaSettingLogic(ctx context.Context, s *svc.ServiceContext) *SetOtaSettingLogic {
	return &SetOtaSettingLogic{ctx: ctx, svcCtx: s}
}

// SetOtaSetting 设置升级偏好。
func (l *SetOtaSettingLogic) SetOtaSetting(in *pb.OtaSetPreference) (*pb.OtaSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	if !model.CanAccess(in.Access, in.Id) {
		return nil, status.Error(codes.NotFound, "设备不存在")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.SetOtaSetting)
}
