package logic

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetDeviceTimelineLogic 承接查询采样心跳和在线区间的请求。
type GetDeviceTimelineLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetDeviceTimelineLogic 为本次运维请求绑定上下文及设备服务。
func NewGetDeviceTimelineLogic(ctx context.Context, s *svc.ServiceContext) *GetDeviceTimelineLogic {
	return &GetDeviceTimelineLogic{ctx: ctx, svcCtx: s}
}

// GetDeviceTimeline 查询采样心跳和在线区间。
func (l *GetDeviceTimelineLogic) GetDeviceTimeline(in *pb.OpsWindowRequest) (*pb.OpsTimeline, error) {
	if in == nil {
		return nil, opsBad
	}
	if !model.CanAccess(in.Access, in.DeviceId) {
		return nil, opsMissing
	}
	if !model.CanRead(in.Access, in.DeviceId, "last_heartbeat_at") {
		return nil, opsDenied
	}
	if in.FromMs <= 0 || in.ToMs <= in.FromMs || in.ToMs-in.FromMs > 31*24*3600*1000 || in.ToMs > time.Now().Add(time.Minute).UnixMilli() {
		return nil, opsBad
	}
	// 使用同一快照读取采样点和区间，避免分页期间新增上报造成时间线错位。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.OpsTimeline, error) {
		return o.Timeline(l.ctx, in.Access, in.DeviceId, time.UnixMilli(in.FromMs), time.UnixMilli(in.ToMs))
	})
}
