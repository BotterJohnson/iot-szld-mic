package model

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ActivateFleetDevice 只允许明确激活动作将未激活设备首次置为已启用。
func (f Fleet) ActivateFleetDevice(ctx context.Context, in *pb.FleetActivateRequest) (*pb.FleetResult, error) {
	return f.transition(ctx, in.Access, in.Id, in.EventId, in.Reason, "inactive", "enabled")
}

// SetFleetStatus 禁用和恢复各有明确前态，不允许用恢复绕过首次激活。
func (f Fleet) SetFleetStatus(ctx context.Context, in *pb.FleetStatusRequest) (*pb.FleetResult, error) {
	if in.Enabled == nil {
		return nil, fleetBad
	}
	if *in.Enabled {
		return f.transition(ctx, in.Access, in.Id, in.EventId, in.Reason, "disabled", "enabled")
	}
	return f.transition(ctx, in.Access, in.Id, in.EventId, in.Reason, "enabled", "disabled")
}

// transition 在同一设备锁下按事件号核对原意，再同时更新状态与追踪记录。
func (f Fleet) transition(ctx context.Context, a *pb.DeviceAccess, id *int64, event, reason, from, to string) (*pb.FleetResult, error) {
	if err := fleetID(a, id); err != nil {
		return nil, err
	}
	event, reason = strings.TrimSpace(event), strings.TrimSpace(reason)
	if !fleetText(event, 128) || !fleetText(reason, 512) {
		return nil, fleetBad
	}
	_, state, err := f.lockDevice(ctx, *id)
	if err != nil {
		return nil, err
	}
	var same bool
	err = f.Tx.QueryRowContext(ctx, `SELECT from_status IS NOT DISTINCT FROM $3 AND to_status=$4 AND
 operator_id IS NOT DISTINCT FROM $5 AND reason=$6 FROM device.device_lifecycle_log WHERE device_id=$1 AND event_id=$2`, *id, event, from, to, a.ActorId, reason).Scan(&same)
	if err == nil {
		if !same {
			return nil, fleetMismatch
		}
		return &pb.FleetResult{Id: *id}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if state != from {
		return nil, fleetMismatch
	}
	_, err = f.Tx.ExecContext(ctx, `WITH changed AS (
 UPDATE device.device SET status=$2,updated_at=clock_timestamp() WHERE id=$1 RETURNING updated_at)
 INSERT INTO device.device_lifecycle_log(id,device_id,event_id,from_status,to_status,operator_id,reason,occurred_at)
 SELECT $3,$1,$4,$5,$2,$6,$7,updated_at FROM changed`, *id, to, idgen.Device(), event, from, a.ActorId, reason)
	if err != nil {
		return nil, err
	}
	return &pb.FleetResult{Id: *id, ChangedFields: []string{"status"}}, nil
}

// GetFleetHistory 只向可读生命周期状态的角色返回当前设备的变更轨迹。
func (f Fleet) GetFleetHistory(ctx context.Context, in *pb.FleetHistoryRequest) (*pb.FleetEvents, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	if !CanRead(in.Access, *in.Id, "status") {
		return nil, fleetDenied
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return nil, fleetBad
	}
	if _, _, err := f.lockDevice(ctx, *in.Id); err != nil {
		return nil, err
	}
	out := &pb.FleetEvents{}
	if err := f.Tx.QueryRowContext(ctx, "SELECT count(*) FROM device.device_lifecycle_log WHERE device_id=$1", *in.Id).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := f.Tx.QueryContext(ctx, `SELECT event_id,from_status,to_status,operator_id,reason,floor(extract(epoch FROM occurred_at))::bigint
 FROM device.device_lifecycle_log WHERE device_id=$1 ORDER BY occurred_at DESC,id DESC LIMIT $2 OFFSET $3`, *in.Id, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		event := &pb.FleetEvent{}
		if err = rows.Scan(&event.EventId, &event.FromStatus, &event.ToStatus, &event.OperatorId, &event.Reason, &event.OccurredAt); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, event)
	}
	return out, rows.Err()
}
