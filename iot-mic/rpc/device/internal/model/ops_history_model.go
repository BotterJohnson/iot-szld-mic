package model

import (
	"context"
	"database/sql"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// opsMillis 保留业务空值和毫秒零值的区别。
func opsMillis(t sql.NullTime) *int64 {
	if !t.Valid {
		return nil
	}
	ms := t.Time.UnixMilli()
	return &ms
}

// Snapshot 无上报设备仍返回未上报；超出有效证据窗口的在线状态降为未知。
func (o Operations) Snapshot(ctx context.Context, a *pb.DeviceAccess, id int64) (*pb.OpsSnapshot, error) {
	var heartbeat, reported, event sql.NullTime
	data := &pb.OpsSnapshot{}
	err := o.Tx.QueryRowContext(ctx, `SELECT s.id IS NOT NULL,
        CASE WHEN NOT p.online THEN 'offline'
             WHEN p.online AND greatest(p.started_at,s.last_heartbeat_at)+interval '60 second'>statement_timestamp() THEN 'online'
             ELSE 'unknown' END,
        s.last_heartbeat_at,s.last_reported_at,s.state_event_at,s.reported_hardware_code,s.firmware_version,
        s.usage_state,s.raw_run_status,s.mode_value,s.frequency_hz,s.reported_seconds,s.light,s.sound
        FROM device.device d LEFT JOIN device.device_state s ON s.device_id=d.id
        LEFT JOIN device.connectivity_period p ON p.device_id=d.id AND p.ended_at IS NULL
        WHERE d.id=$1`, id).Scan(&data.Reported, &data.Connectivity, &heartbeat, &reported, &event, &data.HardwareCode,
		&data.FirmwareVersion, &data.UsageState, &data.RawRunStatus, &data.ModeValue, &data.FrequencyHz, &data.ReportedSeconds, &data.Light, &data.Sound)
	if err != nil {
		return nil, err
	}
	if CanRead(a, id, "last_heartbeat_at") {
		data.LastHeartbeatAtMs = opsMillis(heartbeat)
	} else {
		data.Connectivity = "unknown"
	}
	if !CanRead(a, id, "hardware_code") {
		data.HardwareCode = nil
	}
	if !CanRead(a, id, "firmware_version") {
		data.FirmwareVersion = nil
	}
	if CanRead(a, id, "running_state") {
		data.LastReportedAtMs = opsMillis(reported)
		data.StateEventAtMs = opsMillis(event)
	} else {
		data.UsageState = nil
		data.RawRunStatus = nil
		data.ModeValue = nil
		data.FrequencyHz = nil
		data.ReportedSeconds = nil
		data.Light = nil
		data.Sound = nil
	}
	return data, nil
}

// Timeline 仅查询未过期心跳以及查询窗口内区间。容量超界时拒绝，禁止截断后伪造未知段。
func (o Operations) Timeline(ctx context.Context, a *pb.DeviceAccess, id int64, from, to time.Time) (*pb.OpsTimeline, error) {
	rows, err := o.Tx.QueryContext(ctx, `SELECT received_at,gap_ms,CASE WHEN $4 THEN hardware_code END,CASE WHEN $5 THEN version END
        FROM device.heartbeat_sample WHERE device_id=$1 AND received_at>=$2 AND received_at<$3 AND expires_at>statement_timestamp()
        ORDER BY received_at LIMIT 10001`, id, from, to, CanRead(a, id, "hardware_code"), CanRead(a, id, "firmware_version"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	data := &pb.OpsTimeline{}
	for rows.Next() {
		var at time.Time
		h := &pb.OpsHeartbeat{}
		if err := rows.Scan(&at, &h.GapMs, &h.HardwareCode, &h.FirmwareVersion); err != nil {
			return nil, err
		}
		if len(data.Samples) == 10000 {
			return nil, ErrOpsConflict
		}
		h.ReceivedAtMs = at.UnixMilli()
		data.Samples = append(data.Samples, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	periods, err := o.Tx.QueryContext(ctx, `SELECT c.online,greatest(c.started_at,$2),
        least($3,coalesce(c.ended_at,CASE WHEN c.online THEN greatest(c.started_at,s.last_heartbeat_at)+interval '60 second' END),statement_timestamp())
        FROM device.connectivity_period c LEFT JOIN device.device_state s ON c.device_id=s.device_id
        WHERE c.device_id=$1 AND c.started_at<$3 AND (c.ended_at>$2 OR c.ended_at IS NULL)
        ORDER BY c.started_at LIMIT 10001`, id, from, to)
	if err != nil {
		return nil, err
	}
	defer periods.Close()
	cursor := from.UnixMilli()
	// 分段以左闭右开表示，补齐窗口中没有实际证据的间隔。
	emit := func(state string, end int64) {
		if end <= cursor {
			return
		}
		data.Periods = append(data.Periods, &pb.OpsPeriod{State: state, FromMs: cursor, ToMs: end})
		cursor = end
	}
	count := 0
	for periods.Next() {
		var online bool
		var start, end time.Time
		if err := periods.Scan(&online, &start, &end); err != nil {
			return nil, err
		}
		count++
		if count > 10000 {
			return nil, ErrOpsConflict
		}
		if !end.After(start) {
			continue
		}
		emit("unknown", start.UnixMilli())
		state := "offline"
		if online {
			state = "online"
		}
		emit(state, end.UnixMilli())
	}
	if err := periods.Err(); err != nil {
		return nil, err
	}
	emit("unknown", to.UnixMilli())
	return data, nil
}

// Usage 总时长只汇总有起止证据的已结束记录，空页仍保留完整统计。
func (o Operations) Usage(ctx context.Context, id int64, page, size int32) (*pb.OpsUsage, error) {
	result := &pb.OpsUsage{}
	if err := o.Tx.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE status='unresolved'),
        floor(coalesce(sum(extract(epoch FROM ended_at-started_at)*1000) FILTER(WHERE status='completed'),0))::bigint
        FROM device.device_usage WHERE device_id=$1`, id).Scan(&result.Total, &result.Unresolved, &result.CompletedMs); err != nil {
		return nil, err
	}
	rows, err := o.Tx.QueryContext(ctx, `SELECT id,started_at,ended_at,status,mode_value,end_reason FROM device.device_usage
        WHERE device_id=$1 ORDER BY started_at DESC,id DESC LIMIT $2 OFFSET $3`, id, size, int64(page-1)*int64(size))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var start time.Time
		var end sql.NullTime
		item := &pb.OpsSession{}
		if err = rows.Scan(&item.Id, &start, &end, &item.Status, &item.ModeValue, &item.EndReason); err != nil {
			return nil, err
		}
		item.StartedAtMs = start.UnixMilli()
		item.EndedAtMs = opsMillis(end)
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}
