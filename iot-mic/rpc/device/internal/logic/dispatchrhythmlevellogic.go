package logic

import (
	"context"
	"encoding/hex"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// DispatchRhythmLevelLogic 负责设备侧档位下发、流水占位和应答校验。
type DispatchRhythmLevelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewDispatchRhythmLevelLogic 为本次下发绑定运维服务。
func NewDispatchRhythmLevelLogic(ctx context.Context, s *svc.ServiceContext) *DispatchRhythmLevelLogic {
	return &DispatchRhythmLevelLogic{ctx: ctx, svcCtx: s}
}

// validRhythmPayload 复核静态原值或动态数据区，动态频率以十分之一赫兹编码。
func validRhythmPayload(in *pb.RhythmDispatchRequest) bool {
	if in.VersionId == nil || in.LevelId == nil || !opsRequestID.MatchString(in.RequestId) || in.TotalMinutes < 1 || in.TotalMinutes > 64*255 {
		return false
	}
	if in.Protocol == "09C6" {
		return in.StaticRate > 0 && in.PrescriptionNo == 0 && in.PayloadHex == ""
	}
	if in.Protocol != "09CA" || in.StaticRate != 0 || len(in.PayloadHex) < 10 || len(in.PayloadHex) > (3+64*2)*2 || strings.ToUpper(in.PayloadHex) != in.PayloadHex {
		return false
	}
	// 与 rhythm.level_payload 保持一致，兼容历史零值与负主键。
	number := int32((*in.LevelId%255+254)%255 + 1)
	data, err := hex.DecodeString(in.PayloadHex)
	if err != nil || number != in.PrescriptionNo || int32(data[0]) != number || data[1] != 1 || len(data) != 3+int(data[2])*2 {
		return false
	}
	var total int32
	for i := 3; i < len(data); i += 2 {
		if data[i] < 10 || data[i] > 80 || data[i+1] == 0 {
			return false
		}
		total += int32(data[i+1])
	}
	return total == in.TotalMinutes
}

// rhythmEnvelope 仅组装已核验的协议参数，设备编号来自提交成功的流水预留。
func rhythmEnvelope(no string, in *pb.RhythmDispatchRequest) commandEnvelope {
	return commandEnvelope{DeviceNo: no, RequestID: in.RequestId, Command: "rhythm", Protocol: in.Protocol,
		StaticRate: in.StaticRate, TotalMinutes: in.TotalMinutes, PrescriptionNo: in.PrescriptionNo, PayloadHex: in.PayloadHex}
}

// DispatchRhythmLevel 事务提交后才分派指令，重复请求只返回已有记录，超时不补发静态指令。
func (l *DispatchRhythmLevelLogic) DispatchRhythmLevel(in *pb.RhythmDispatchRequest) (*pb.OpsCommand, error) {
	if in == nil {
		return nil, opsBad
	}
	if err := rhythmAccess(in.Access, in.DeviceId); err != nil {
		return nil, err
	}
	if !validRhythmPayload(in) {
		return nil, opsBad
	}
	gateway, err := commandGateway()
	if err != nil {
		return nil, err
	}
	// 在设备行锁内比对实际型号、能力和完整发布档位标识。
	reservation, err := opsTx(l.ctx, l.svcCtx, false, func(o model.Operations) (*model.CommandReservation, error) {
		return o.ReserveRhythm(l.ctx, in)
	})
	if err != nil {
		return nil, err
	}
	if !reservation.Fresh {
		return reservation.Command, nil
	}
	return gateway.deliver(l.ctx, l.svcCtx, *in.DeviceId, rhythmEnvelope(reservation.No, in))
}
