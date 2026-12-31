package model

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// Operations 在一次请求的同一事务中处理运维记录，设备行锁串行化同机事件。
type Operations struct{ Tx *sql.Tx }

// OpsEvent 用独立字段区分网关心跳与纯运行状态事件。
type OpsEvent struct {
	No                        string
	At                        time.Time
	State                     *pb.OpsRunState
	Heartbeat                 bool
	Hardware, Version         string
	SampleInterval, Retention time.Duration
}

// ErrOpsConflict 只暴露稳定分类，禁止数据库原始错误跨服务。
var ErrOpsConflict = errors.New("运维状态不允许本次操作")

// OnlineWindow 只在最近有效心跳窗口内显示在线，采集空窗不补造离线。
const OnlineWindow = time.Minute

// lockNumber 只采信已建档的通信编号，按设备串行化所有运维事件。
func (o Operations) lockNumber(ctx context.Context, no string) (int64, error) {
	var id int64
	err := o.Tx.QueryRowContext(ctx, "SELECT id FROM device.device WHERE lower(device_no)=lower($1) FOR UPDATE", no).Scan(&id)
	return id, err
}

// RecordedEvent 只在心跳实际前进时携带稳定主键，避免纯状态上报刷新缓存。
type RecordedEvent struct {
	Applied         bool
	HeartbeatDevice *int64
}

// Record 各时钟独立前进。迟到心跳可以补充心跳与固件，不能覆盖较新的运行证据。
func (o Operations) Record(ctx context.Context, e OpsEvent) (*RecordedEvent, error) {
	id, err := o.lockNumber(ctx, e.No)
	if err != nil {
		return nil, err
	}
	var last, stateAt sql.NullTime
	var oldCode, oldVersion sql.NullString
	err = o.Tx.QueryRowContext(ctx, `SELECT last_heartbeat_at,state_event_at,reported_hardware_code,firmware_version FROM device.device_state WHERE device_id=$1 FOR UPDATE`, id).Scan(&last, &stateAt, &oldCode, &oldVersion)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = o.Tx.ExecContext(ctx, "INSERT INTO device.device_state(id,device_id) VALUES($1,$2)", idgen.Device(), id); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	heart := e.Heartbeat && (!last.Valid || e.At.After(last.Time))
	state := e.State != nil && (!stateAt.Valid || e.At.After(stateAt.Time))
	if state {
		if state, err = o.applyUsage(ctx, id, e); err != nil {
			return nil, err
		}
	}
	if !heart && !state {
		return &RecordedEvent{}, nil
	}
	if heart {
		if _, err = o.Tx.ExecContext(ctx, `UPDATE device.device_state SET last_heartbeat_at=$2,
            reported_hardware_code=nullif($3,''),firmware_version=nullif($4,''),
            hardware_id=(SELECT id FROM device.device_hardware WHERE code=$3 AND enabled)
            WHERE device_id=$1`, id, e.At, e.Hardware, e.Version); err != nil {
			return nil, err
		}
		if err = o.sample(ctx, id, e, last, oldCode.String != e.Hardware || oldVersion.String != e.Version); err != nil {
			return nil, err
		}
		if _, err = o.advancePeriod(ctx, id, e.At, "online", last); err != nil {
			return nil, err
		}
	}
	if state {
		s := e.State
		if _, err = o.Tx.ExecContext(ctx, `UPDATE device.device_state SET state_event_at=$2,
            usage_state=coalesce(nullif($3,''),usage_state),raw_run_status=coalesce($4,raw_run_status),
            mode_value=coalesce($5,mode_value),frequency_hz=coalesce($6,frequency_hz),reported_seconds=coalesce($7,reported_seconds),
            light=coalesce($8,light),sound=coalesce($9,sound) WHERE device_id=$1`,
			id, e.At, s.UsageState, s.RawRunStatus, s.ModeValue, s.FrequencyHz, s.ReportedSeconds, s.Light, s.Sound); err != nil {
			return nil, err
		}
	}
	_, err = o.Tx.ExecContext(ctx, "UPDATE device.device_state SET last_reported_at=greatest(last_reported_at,$2),updated_at=statement_timestamp() WHERE device_id=$1", id, e.At)
	if err != nil {
		return nil, err
	}
	result := &RecordedEvent{Applied: true}
	if heart {
		result.HeartbeatDevice = &id
	}
	return result, nil
}

// sample 记录距上一真实心跳的间隔，首包、硬件变化、版本变化和升级确认均保留证据。
func (o Operations) sample(ctx context.Context, id int64, e OpsEvent, last sql.NullTime, changed bool) error {
	var gap *int64
	if last.Valid {
		delta := e.At.UnixMilli() - last.Time.UnixMilli()
		gap = &delta
	}
	var due, ota bool
	// 首个有效版本即使与升级前相同也要留样。无版本的重复心跳和已被后续升级覆盖的旧任务不能绕过采样间隔。
	if err := o.Tx.QueryRowContext(ctx, `SELECT NOT EXISTS(
        SELECT FROM device.heartbeat_sample WHERE device_id=$1 AND received_at>$2),
        $4::boolean AND EXISTS(SELECT FROM (
            SELECT status,transferred_at,reported_at FROM device.ota_target
            WHERE device_id=$1 AND status IN ('transferred','sending','awaiting_ack')
            ORDER BY coalesce(transferred_at,updated_at) DESC,id DESC LIMIT 1
        ) x WHERE x.status='transferred' AND x.transferred_at<$3 AND x.reported_at IS NULL)`,
		id, e.At.Add(-e.SampleInterval), e.At, e.Version != "").Scan(&due, &ota); err != nil {
		return err
	}
	if e.Version != "" {
		if err := ObserveOtaHeartbeat(ctx, o.Tx, id, e.At, e.Version); err != nil {
			return err
		}
	}
	if last.Valid && !due && !ota && !changed {
		return nil
	}
	_, err := o.Tx.ExecContext(ctx, `INSERT INTO device.heartbeat_sample(id,device_id,received_at,gap_ms,hardware_code,version,expires_at)
        VALUES($1,$2,$3,$4,nullif($5,''),nullif($6,''),$7) ON CONFLICT(device_id,received_at) DO NOTHING`,
		idgen.Device(), id, e.At, gap, e.Hardware, e.Version, e.At.Add(e.Retention))
	return err
}

// applyUsage 先按来源和开始事件号去重。没有明确停机证据时只结为待核实，不补结束时间。
func (o Operations) applyUsage(ctx context.Context, id int64, e OpsEvent) (bool, error) {
	s := e.State
	if s.UsageState == "" {
		return true, nil
	}
	if s.UsageState == "using" {
		var duplicate bool
		if err := o.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.device_usage WHERE device_id=$1 AND source='gateway' AND start_event_id=$2)`, id, s.EventId).Scan(&duplicate); err != nil {
			return false, err
		}
		if duplicate {
			return false, nil
		}
	}
	if s.UsageState == "idle" {
		_, err := o.Tx.ExecContext(ctx, `UPDATE device.device_usage SET status='completed',ended_at=$2,end_reason='stop',updated_at=statement_timestamp()
            WHERE device_id=$1 AND status='running' AND started_at<=$2`, id, e.At)
		return err == nil, err
	}
	if _, err := o.Tx.ExecContext(ctx, `UPDATE device.device_usage SET status='unresolved',end_reason='missing_stop',updated_at=statement_timestamp()
        WHERE device_id=$1 AND status='running' AND started_at<=$2`, id, e.At); err != nil {
		return false, err
	}
	if s.UsageState == "unknown" {
		return true, nil
	}
	_, err := o.Tx.ExecContext(ctx, `INSERT INTO device.device_usage(id,device_id,source,start_event_id,started_at,mode_value)
        VALUES($1,$2,'gateway',$3,$4,$5)`, idgen.Device(), id, s.EventId, e.At, s.ModeValue)
	return err == nil, err
}

// Connectivity 由独立连接事件推进区间，不能用连接事件冒充心跳或运行状态。
func (o Operations) Connectivity(ctx context.Context, no string, at time.Time, state string) (bool, error) {
	id, err := o.lockNumber(ctx, no)
	if err != nil {
		return false, err
	}
	var last sql.NullTime
	err = o.Tx.QueryRowContext(ctx, "SELECT last_heartbeat_at FROM device.device_state WHERE device_id=$1", id).Scan(&last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if last.Valid && !at.After(last.Time) {
		return false, nil
	}
	return o.advancePeriod(ctx, id, at, state, last)
}

// advancePeriod 真实离线和采集未知分开处理，晚到心跳不会重新打开已结束的区间。
func (o Operations) advancePeriod(ctx context.Context, id int64, at time.Time, state string, last sql.NullTime) (bool, error) {
	var prior int64
	var online bool
	var start time.Time
	var end sql.NullTime
	err := o.Tx.QueryRowContext(ctx, `SELECT id,online,started_at,ended_at FROM device.connectivity_period
        WHERE device_id=$1 ORDER BY started_at DESC LIMIT 1 FOR UPDATE`, id).Scan(&prior, &online, &start, &end)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err == nil && (!at.After(start) || end.Valid && !at.After(end.Time)) {
		return false, nil
	}
	next := state == "online"
	if err == nil && !end.Valid {
		stop := at
		if online {
			evidence := start
			if last.Valid && last.Time.After(start) {
				evidence = last.Time
			}
			if until := evidence.Add(OnlineWindow); until.Before(at) {
				stop = until
			}
		}
		if state != "unknown" && online == next && stop.Equal(at) {
			return false, nil
		}
		if _, err = o.Tx.ExecContext(ctx, "UPDATE device.connectivity_period SET ended_at=$2 WHERE id=$1", prior, stop); err != nil {
			return false, err
		}
	} else if state == "unknown" {
		return false, nil
	}
	if state == "unknown" {
		return true, nil
	}
	_, err = o.Tx.ExecContext(ctx, "INSERT INTO device.connectivity_period(id,device_id,online,started_at) VALUES($1,$2,$3,$4)", idgen.Device(), id, next, at)
	return err == nil, err
}

// ExpireSamples 按过期索引分批回收，已由并行清理事务锁定的记录直接跳过。
func (o Operations) ExpireSamples(ctx context.Context, limit int32) (int64, error) {
	res, err := o.Tx.ExecContext(ctx, `WITH expired AS (SELECT id FROM device.heartbeat_sample
        WHERE expires_at<=statement_timestamp() ORDER BY expires_at,id LIMIT $1 FOR UPDATE SKIP LOCKED)
        DELETE FROM device.heartbeat_sample t USING expired e WHERE t.id=e.id`, limit)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
