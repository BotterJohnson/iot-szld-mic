package model

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// RhythmDevice 从有效能力视图读取全局、型号与单机覆盖的最终结果，不向律动服务传设备编号。
func (o Operations) RhythmDevice(ctx context.Context, id int64) (*pb.RhythmDeviceProfile, error) {
	profile := &pb.RhythmDeviceProfile{}
	var enabled bool
	err := o.Tx.QueryRowContext(ctx, `SELECT d.model_id, d.status='enabled' AND
      (d.model_id IS NULL OR EXISTS (SELECT FROM device.device_model m JOIN device.device_product p ON p.id=m.product_id
        WHERE m.id=d.model_id AND m.enabled AND p.enabled))
      FROM device.device d WHERE d.id=$1`, id).Scan(&profile.ModelId, &enabled)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, ErrOpsConflict
	}
	rows, err := o.Tx.QueryContext(ctx, `SELECT code FROM device.effective_device_capability WHERE device_id=$1 AND enabled ORDER BY code COLLATE "C"`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		profile.Capabilities = append(profile.Capabilities, code)
	}
	return profile, rows.Err()
}

// fitsRhythm 型号与能力快照必须保持一致，并同时满足目录的型号白名单、必需能力和实际协议。
func fitsRhythm(in *pb.RhythmDispatchRequest, current *pb.RhythmDeviceProfile) bool {
	if (in.ExpectedModelId == nil) != (current.ModelId == nil) || in.GetExpectedModelId() != current.GetModelId() {
		return false
	}
	if len(in.ModelIds) > 0 && (current.ModelId == nil || !slices.Contains(in.ModelIds, *current.ModelId)) {
		return false
	}
	expected := slices.Clone(in.ExpectedCapabilities)
	slices.Sort(expected)
	if !slices.Equal(expected, current.Capabilities) {
		return false
	}
	for _, code := range in.RequiredCapabilities {
		if _, ok := slices.BinarySearch(current.Capabilities, code); !ok {
			return false
		}
	}
	if slices.Contains(current.Capabilities, "dynamic_frequency") {
		return in.Protocol == "09CA"
	}
	return in.Protocol == "09C6"
}

// ReserveRhythm 按档案写入的相同顺序取得配置共享锁、设备行锁和型号产品共享锁，只在提交前锁定。
func (o Operations) ReserveRhythm(ctx context.Context, in *pb.RhythmDispatchRequest) (*CommandReservation, error) {
	// 与 Fleet.lockConfig 的排他锁互斥，避免预留期间型号默认值或单机例外被替换。
	if _, err := o.Tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock_shared(51005,8)"); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("rhythm:%d:%d:%s:%d", *in.VersionId, *in.LevelId, in.Protocol, in.PrescriptionNo)
	// 先比对操作人、任务与原指令，已存在的同一请求只回读流水。
	return o.reserveCommand(ctx, *in.DeviceId, in.Access.ActorId, in.RequestId, key, func() error {
		profile, err := o.RhythmDevice(ctx, *in.DeviceId)
		if err != nil {
			return err
		}
		if !fitsRhythm(in, profile) {
			return ErrOpsConflict
		}
		err = (Fleet{Tx: o.Tx}).requireModel(ctx, profile.ModelId)
		if errors.Is(err, fleetMismatch) {
			return ErrOpsConflict
		}
		return err
	})
}

// MatchRhythmReceipt 只有应答状态可带设备应答码，09CB 还需匹配原任务的单字节处方编号。
func MatchRhythmReceipt(protocol string, number int32, r *pb.OpsReceipt) bool {
	if r.Status != "ack" {
		return r.AckCode == "" && r.PrescriptionNo == nil
	}
	switch protocol {
	case "09C6":
		return number == 0 && r.AckCode == "09C6" && r.PrescriptionNo == nil
	case "09CA":
		return number > 0 && number <= 255 && r.AckCode == "09CB" && r.GetPrescriptionNo() == number
	}
	return false
}

// matchCommandReceipt 异步回执以已持久化的流水比对协议，禁止用相同处方号跨任务确认。
func matchCommandReceipt(command string, r *pb.OpsReceipt) bool {
	if !strings.HasPrefix(command, "rhythm:") {
		return r.AckCode == "" && r.PrescriptionNo == nil
	}
	key := strings.Split(command, ":")
	if len(key) != 5 {
		return false
	}
	number, err := strconv.ParseInt(key[4], 10, 32)
	return err == nil && MatchRhythmReceipt(key[3], int32(number), r)
}
