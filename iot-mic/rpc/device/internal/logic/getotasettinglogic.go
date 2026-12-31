package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetOtaSettingLogic 处理读取升级偏好请求。
type GetOtaSettingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetOtaSettingLogic 绑定本次读取升级偏好的依赖。
func NewGetOtaSettingLogic(ctx context.Context, s *svc.ServiceContext) *GetOtaSettingLogic {
	return &GetOtaSettingLogic{ctx: ctx, svcCtx: s}
}

// GetOtaSetting 读取升级偏好。
func (l *GetOtaSettingLogic) GetOtaSetting(in *pb.OtaDevice) (*pb.OtaPreference, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	if !model.CanAccess(in.Access, in.Id) {
		return nil, status.Error(codes.NotFound, "设备不存在")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.GetOtaSetting)
}
