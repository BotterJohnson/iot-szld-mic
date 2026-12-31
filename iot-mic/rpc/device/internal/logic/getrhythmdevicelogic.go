package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetRhythmDeviceLogic 在当前动作的设备范围内提供律动适配所需信息。
type GetRhythmDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetRhythmDeviceLogic 为本次适配查询绑定设备服务。
func NewGetRhythmDeviceLogic(ctx context.Context, s *svc.ServiceContext) *GetRhythmDeviceLogic {
	return &GetRhythmDeviceLogic{ctx: ctx, svcCtx: s}
}

// rhythmAccess 保留历史设备主键零值，禁止缺失身份、设备主键或越权访问。
func rhythmAccess(access *pb.DeviceAccess, id *int64) error {
	if access.GetActorId() <= 0 {
		return opsDenied
	}
	if id == nil {
		return opsBad
	}
	if !model.CanAccess(access, *id) {
		return opsMissing
	}
	return nil
}

// GetRhythmDevice 在只读快照内读取已启用设备的型号与最终生效能力。
func (l *GetRhythmDeviceLogic) GetRhythmDevice(in *pb.RhythmDeviceRequest) (*pb.RhythmDeviceProfile, error) {
	if in == nil {
		return nil, opsBad
	}
	if err := rhythmAccess(in.Access, in.DeviceId); err != nil {
		return nil, err
	}
	// 读取档案和能力使用同一数据库快照，实际发送前还需再次核对。
	return opsTx(l.ctx, l.svcCtx, true, func(o model.Operations) (*pb.RhythmDeviceProfile, error) {
		return o.RhythmDevice(l.ctx, *in.DeviceId)
	})
}
