package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ValidateGrantTargetsLogic 核验授权时提交的字段和设备。
type ValidateGrantTargetsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewValidateGrantTargetsLogic 绑定本次授权核验的上下文和服务依赖。
func NewValidateGrantTargetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ValidateGrantTargetsLogic {
	return &ValidateGrantTargetsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ValidateGrantTargets 对照在档设备和字段目录批量校验授权目标。
func (l *ValidateGrantTargetsLogic) ValidateGrantTargets(in *pb.ValidateGrantTargetsRequest) (*pb.ValidateGrantTargetsResponse, error) {
	reply := &pb.ValidateGrantTargetsResponse{}
	for _, field := range grantfields.All() {
		reply.Fields = append(reply.Fields, &pb.GrantField{Code: field.Code, Name: field.Name, Writable: field.Writable})
	}
	for _, code := range in.GetFieldCodes() {
		if !grantfields.Allowed(code, false) {
			return reply, nil
		}
	}
	for _, code := range in.GetWriteFields() {
		if !grantfields.Allowed(code, true) {
			return reply, nil
		}
	}
	reply.Valid = true
	if len(in.GetDeviceIds()) > 0 {
		valid, err := l.svcCtx.Devices.ContainsAll(l.ctx, in.DeviceIds)
		if err != nil {
			return nil, status.Error(codes.Unavailable, "设备授权核验暂不可用")
		}
		reply.Valid = valid
	}
	return reply, nil
}
