package location

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var requestCode = regexp.MustCompile("^[A-Za-z0-9_-]{1,96}$")
var errBudget = status.Error(codes.FailedPrecondition, "本月定位额度已用完")
var errInactive = status.Error(codes.FailedPrecondition, "定位策略未配置或不可用")
var errBusy = status.Error(codes.FailedPrecondition, "已有定位任务待核实")
var errBadRequest = status.Error(codes.InvalidArgument, "定位参数无效")
var errNotFound = status.Error(codes.NotFound, "定位资源不存在")
var errUnavailable = status.Error(codes.Unavailable, "定位服务暂不可用")

// classify 只上报固定状态，不向调用方暴露设备标识、位置、数据库或渠道错误。
func classify(err error) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, errBudget), errors.Is(err, errInactive), errors.Is(err, errBusy), errors.Is(err, errBadRequest), errors.Is(err, errNotFound):
		return err
	case errors.Is(err, sql.ErrNoRows):
		return errNotFound
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "定位请求超时")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "定位请求已取消")
	case errors.As(err, &pg) && pg.Code == "23505":
		return status.Error(codes.AlreadyExists, "定位记录已存在")
	}
	return errUnavailable
}

// processDue 只扫描双开关开启且预算尚未耗尽的到期设备，真正发送前在事务内重复核验。
func (s *Service) processDue(ctx context.Context) error {
	start, end := monthWindow(time.Now())
	rows, err := s.db.QueryContext(ctx, `SELECT s.device_id FROM device.location_setting s
 JOIN device.location_policy p ON s.policy_id=p.id
 WHERE s.enabled AND p.enabled AND s.next_at<=clock_timestamp()
 AND p.monthly_limit>(SELECT count(*) FROM device.location_task t WHERE t.policy_id=p.id AND t.started_at>=$1 AND t.started_at<$2)
 AND NOT EXISTS (SELECT FROM device.location_task t WHERE t.device_id=s.device_id AND t.status IN ('queued','running'))
 ORDER BY s.next_at,s.device_id LIMIT 100`, start, end)
	if err != nil {
		return err
	}
	defer rows.Close()
	var devices []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return err
		}
		devices = append(devices, id)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	var failure error
	for _, id := range devices {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// 同设备同计划的多实例竞争由行锁和请求号化解，额度或开关刚变化则本轮跳过。
		runCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err = s.dispatch(runCtx, id, nil, "")
		cancel()
		if err != nil && status.Code(err) != codes.FailedPrecondition && status.Code(err) != codes.NotFound {
			failure = err
		}
	}
	return failure
}

// reservation 提交后才允许发起调用，已有请求只回显任务。
type reservation struct {
	taskID          int64
	requestID, mode string
	existing        bool
}

// reserve 串行核对单机、策略与当月预算。先占用额度再释放锁，不在网络调用期间持有事务。
func reserve(ctx context.Context, tx *sql.Tx, deviceID int64, operator *int64, key string) (reservation, error) {
	var r reservation
	var policyID int64
	var enabled bool
	var next *time.Time
	err := tx.QueryRowContext(ctx, `SELECT policy_id,enabled,next_at FROM device.location_setting WHERE device_id=$1 FOR UPDATE`, deviceID).Scan(&policyID, &enabled, &next)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errInactive
	}
	if err != nil {
		return r, err
	}
	if operator != nil {
		err = tx.QueryRowContext(ctx, `SELECT id FROM device.location_task WHERE device_id=$1 AND operator_id=$2 AND request_id=$3 AND source='manual'`, deviceID, *operator, key).Scan(&r.taskID)
		if err == nil {
			r.existing = true
			return r, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return r, err
		}
	}
	var policyOn bool
	var limit, interval int32
	err = tx.QueryRowContext(ctx, `SELECT enabled,monthly_limit,interval_days,query_mode FROM device.location_policy WHERE id=$1 FOR UPDATE`, policyID).Scan(&policyOn, &limit, &interval, &r.mode)
	if err != nil {
		return r, err
	}
	var now time.Time
	var pending bool
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp(),EXISTS(SELECT FROM device.location_task WHERE device_id=$1 AND status IN ('queued','running'))`, deviceID).Scan(&now, &pending); err != nil {
		return r, err
	}
	if pending {
		return r, errBusy
	}
	scheduled := now
	source := "manual"
	if operator == nil {
		if !enabled || !policyOn || next == nil || next.After(now) {
			return r, errInactive
		}
		source = "auto"
		scheduled = *next
		key = fmt.Sprintf("auto:%d:%d:%d", deviceID, policyID, scheduled.UnixMicro())
	}
	start, end := monthWindow(now)
	var used int64
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM device.location_task WHERE policy_id=$1 AND started_at>=$2 AND started_at<$3`, policyID, start, end).Scan(&used); err != nil {
		return r, err
	}
	if used >= int64(limit) {
		return r, errBudget
	}
	r.taskID = idgen.Device()
	r.requestID = key
	_, err = tx.ExecContext(ctx, `INSERT INTO device.location_task(id,device_id,policy_id,source,operator_id,request_id,scheduled_at,started_at,status)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,'running')`, r.taskID, deviceID, policyID, source, operator, key, scheduled, now)
	if err == nil && operator == nil {
		_, err = tx.ExecContext(ctx, `UPDATE device.location_setting SET next_at=$1,updated_at=clock_timestamp() WHERE device_id=$2`, nextSchedule(scheduled, now, interval), deviceID)
	}
	return r, err
}

// dispatch 先原子保存任务，身份或重试冲突时不会二次发送。调用方断开仍须尽力保存渠道结果。
func (s *Service) dispatch(ctx context.Context, deviceID int64, operator *int64, key string) (*pb.LocationTask, error) {
	if s.provider == nil {
		return nil, errUnavailable
	}
	var r reservation
	// 争用时必须等前一笔占用额度的事务提交才能继续。
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var err error
		r, err = reserve(ctx, tx, deviceID, operator, key)
		return err
	})
	if err != nil {
		return nil, classify(err)
	}
	if !r.existing {
		fix, callErr := s.provider.Locate(ctx, deviceID, r.requestID, r.mode)
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		// 坐标、迁移待办与任务结果同时保存，避免可见部分结果。
		err = s.transaction(saveCtx, func(tx *sql.Tx) error {
			return finish(saveCtx, tx, r.taskID, deviceID, fix, callErr)
		})
		if err != nil {
			return nil, classify(err)
		}
	}
	task := &pb.LocationTask{}
	err = scanTask(s.db.QueryRowContext(ctx, `SELECT `+taskFields+` FROM device.location_task WHERE id=$1`, r.taskID), task)
	return task, classify(err)
}

// taskFields 统一使用 Unix 秒和稳定的错误原因，丢弃可能含渠道原文的历史失败信息。
const taskFields = `id,device_id,request_id,source,policy_id,floor(extract(epoch FROM scheduled_at))::bigint,
 floor(extract(epoch FROM started_at))::bigint,floor(extract(epoch FROM finished_at))::bigint,status,
 CASE WHEN reason IN ('outcome_unknown','provider_rejected','invalid_fix') THEN reason
 WHEN status='failed' THEN 'failed' WHEN status='cancelled' THEN 'cancelled' ELSE '' END`

// scanTask 对单条和分页任务使用相同的时间与空值语义。
func scanTask(row interface{ Scan(...any) error }, t *pb.LocationTask) error {
	return row.Scan(&t.Id, &t.DeviceId, &t.RequestId, &t.Source, &t.PolicyId, &t.ScheduledAt, &t.StartedAt, &t.FinishedAt, &t.Status, &t.Reason)
}

// finish 明确失败、已定位和结果未知分别处理，未知不能触发新定位或释放预算。
func finish(ctx context.Context, tx *sql.Tx, id, deviceID int64, fix *Fix, callErr error) error {
	var locked int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM device.location_task WHERE id=$1 AND device_id=$2 AND status='running' FOR UPDATE", id, deviceID).Scan(&locked)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	state, reason := "success", ""
	switch {
	case errors.Is(callErr, errRejected):
		state, reason = "failed", "provider_rejected"
	case callErr != nil:
		state, reason = "running", "outcome_unknown"
	case !fix.valid():
		state, reason = "running", "invalid_fix"
	default:
		if err := savePoint(ctx, tx, id, deviceID, fix); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE device.location_task SET status=$2,reason=NULLIF($3,''),updated_at=clock_timestamp(),
 finished_at=CASE WHEN $2='running' THEN NULL ELSE greatest(started_at,clock_timestamp()) END WHERE id=$1`, id, state, reason)
	return err
}
