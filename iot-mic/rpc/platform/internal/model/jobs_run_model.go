package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// JobClaim 绑定已提交的运行记录，执行和恢复均需核对同一尝试。
type JobClaim struct {
	JobID, LogID int64
	Handler      string
	Timeout      time.Duration
}

var jobSummary = regexp.MustCompile(`^(重叠跳过|任务停用|执行失败|执行超时|清理[0-9]+条|登录[0-9]+条，操作[0-9]+条)$`)

// DueJobs 只扫描到期计划、可领取的队列和需恢复的超时尝试。
func (s JobStore) DueJobs(ctx context.Context) ([]int64, error) {
	rows, err := s.Tx.QueryContext(ctx, `SELECT j.id FROM platform.sys_job j
 LEFT JOIN platform.sys_job_log r ON r.job_id=j.id AND r.status='running'
 WHERE (j.enabled AND coalesce(j.next_run_at,statement_timestamp())<=statement_timestamp())
 OR (r.id IS NULL AND EXISTS(SELECT FROM platform.sys_job_log q WHERE q.job_id=j.id AND q.status='queued' AND q.scheduled_at<=statement_timestamp()))
 OR r.started_at+make_interval(secs=>least(j.timeout_seconds,86400))<=statement_timestamp()
 ORDER BY j.next_run_at NULLS FIRST,j.id LIMIT 32`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// enqueue 调用时已持有任务行锁。首次排队也算繁忙，避免两个相邻请求在领取前绕过 skip。
func (s JobStore) enqueue(ctx context.Context, j *pb.JobView, key, trigger string, scheduled *time.Time) (*pb.JobTriggered, error) {
	skip := false
	if j.OverlapPolicy == "skip" {
		if err := s.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM platform.sys_job_log WHERE job_id=$1 AND status IN ('running','queued'))`, j.Id).Scan(&skip); err != nil {
			return nil, err
		}
	}
	out := &pb.JobTriggered{Id: idgen.Platform(), RunKey: key, Created: true}
	err := s.Tx.QueryRowContext(ctx, `INSERT INTO platform.sys_job_log(id,job_id,run_key,trigger_type,scheduled_at,status,finished_at,summary)
 VALUES($1,$2,$3,$4,coalesce($5::timestamptz,statement_timestamp()),CASE WHEN $6::boolean THEN 'skipped' ELSE 'queued' END,
 CASE WHEN $6 THEN statement_timestamp() END,CASE WHEN $6 THEN '重叠跳过' END) RETURNING status`, out.Id, j.Id, key, trigger, scheduled, skip).Scan(&out.Status)
	return out, err
}

// skipQueued 停用时关闭排队和等待重试的记录，运行中尝试留待实际结束或超时。
func (s JobStore) skipQueued(ctx context.Context, id int64) error {
	_, err := s.Tx.ExecContext(ctx, `UPDATE platform.sys_job_log SET status='skipped',finished_at=clock_timestamp(),summary='任务停用' WHERE job_id=$1 AND status='queued'`, id)
	return err
}

// ClaimJob 只锁单个任务，锁竞争时放弃本次轮询；事务提交后执行独立工作事务。
func (s JobStore) ClaimJob(ctx context.Context, id int64) (*JobClaim, error) {
	j, err := jobScan(s.Tx.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM platform.sys_job WHERE id=$1 FOR UPDATE SKIP LOCKED", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var now time.Time
	if err = s.Tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		return nil, err
	}
	next, valid := jobValid(j, now)
	if j.Enabled && valid != nil {
		// 遗留的未知处理器或无效调度不可执行，关闭自动触发。
		_, err = s.Tx.ExecContext(ctx, "UPDATE platform.sys_job SET enabled=false,next_run_at=NULL,updated_at=clock_timestamp(),updated_by=NULL WHERE id=$1", id)
		if err != nil {
			return nil, err
		}
		j.Enabled = false
	}
	// 正常处理器在执行事务内持有尝试行锁，异常退出会释放锁，只有到达超时边界后才恢复。
	var stale int64
	err = s.Tx.QueryRowContext(ctx, `SELECT id FROM platform.sys_job_log WHERE job_id=$1 AND status='running'
 AND started_at+make_interval(secs=>$2)<=clock_timestamp() FOR UPDATE SKIP LOCKED`, id, min(j.TimeoutSeconds, 86400)).Scan(&stale)
	if err == nil {
		if err = s.failAttempt(ctx, j, stale, true); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if !j.Enabled {
		return nil, s.skipQueued(ctx, id)
	}
	if j.NextRunAt == nil || j.GetNextRunAt() <= now.Unix() {
		if j.NextRunAt != nil {
			// 进程暂停期间错过的触发合并为一次，保留原始到期时刻，避免恢复后执行风暴。
			when := time.Unix(*j.NextRunAt, 0)
			if _, err = s.enqueue(ctx, j, fmt.Sprintf("scheduled:%d", when.Unix()), "scheduled", &when); err != nil {
				return nil, err
			}
		}
		if _, err = s.Tx.ExecContext(ctx, "UPDATE platform.sys_job SET next_run_at=$2 WHERE id=$1", id, next); err != nil {
			return nil, err
		}
	}
	c := &JobClaim{JobID: id, Handler: j.HandlerKey, Timeout: time.Duration(j.TimeoutSeconds) * time.Second}
	err = s.Tx.QueryRowContext(ctx, `WITH candidate AS (SELECT id FROM platform.sys_job_log
 WHERE job_id=$1 AND status='queued' AND scheduled_at<=clock_timestamp()
 AND NOT EXISTS(SELECT FROM platform.sys_job_log WHERE job_id=$1 AND status='running')
 ORDER BY scheduled_at,id LIMIT 1 FOR UPDATE SKIP LOCKED)
 UPDATE platform.sys_job_log l SET status='running',started_at=clock_timestamp() FROM candidate WHERE l.id=candidate.id RETURNING l.id`, id).Scan(&c.LogID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

// FailJob 失败事务回滚后再取得定义锁，防止停用和补记重试相互覆盖。
func (s JobStore) FailJob(ctx context.Context, c *JobClaim, timeout bool) error {
	j, err := s.lockJob(ctx, &c.JobID)
	if err != nil {
		return err
	}
	return s.failAttempt(ctx, j, c.LogID, timeout)
}

// failAttempt 只从运行状态转为失败或超时，终态和下一次排队记录原子写入。
func (s JobStore) failAttempt(ctx context.Context, j *pb.JobView, logID int64, timeout bool) error {
	result, summary := "failed", "执行失败"
	if timeout {
		result, summary = "timeout", "执行超时"
	}
	var key, trigger string
	var attempt int32
	err := s.Tx.QueryRowContext(ctx, `UPDATE platform.sys_job_log SET status=$3,summary=$4,finished_at=clock_timestamp()
 WHERE job_id=$1 AND id=$2 AND status='running' RETURNING run_key,trigger_type,attempt`, j.Id, logID, result, summary).Scan(&key, &trigger, &attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if j.Enabled && attempt <= j.MaxRetries {
		_, err = s.Tx.ExecContext(ctx, `INSERT INTO platform.sys_job_log(id,job_id,run_key,attempt,trigger_type,scheduled_at,status)
 VALUES($1,$2,$3,$4,$5,clock_timestamp()+make_interval(secs=>$6),'queued')`, idgen.Platform(), j.Id, key, attempt+1, trigger, j.RetryDelaySeconds)
	}
	return err
}

// ExecuteJob 工作事务锁住运行记录，操作与成功标记一同提交，崩溃时一同回滚。
func (s JobStore) ExecuteJob(ctx context.Context, c *JobClaim) error {
	var active bool
	err := s.Tx.QueryRowContext(ctx, `SELECT started_at+make_interval(secs=>$3)>clock_timestamp()
 FROM platform.sys_job_log WHERE id=$1 AND job_id=$2 AND status='running' FOR UPDATE`, c.LogID, c.JobID, c.Timeout.Seconds()).Scan(&active)
	if err != nil {
		return err
	}
	if !active {
		return context.DeadlineExceeded
	}
	var summary string
	switch c.Handler {
	case auditCounts:
		var logins, operations int64
		if err = s.Tx.QueryRowContext(ctx, `SELECT
 (SELECT count(*) FROM platform.sys_login_log WHERE occurred_at>=statement_timestamp()-interval '24 hours'),
 (SELECT count(*) FROM platform.sys_operation_log WHERE occurred_at>=statement_timestamp()-interval '24 hours')`).Scan(&logins, &operations); err != nil {
			return err
		}
		summary = fmt.Sprintf("登录%d条，操作%d条", logins, operations)
	case purgeExpired:
		var total int64
		for _, kind := range []string{"login", "operation", "job"} {
			batch, err := s.Purge(ctx, &pb.RetentionPurge{Confirmed: true, Limit: 200, Kind: kind})
			if err != nil {
				return err
			}
			total += batch.Affected
		}
		summary = fmt.Sprintf("清理%d条", total)
	default:
		return badJob
	}
	result, err := s.Tx.ExecContext(ctx, `UPDATE platform.sys_job_log SET status='success',finished_at=clock_timestamp(),summary=$2
 WHERE id=$1 AND status='running' AND started_at+make_interval(secs=>$3)>clock_timestamp()`, c.LogID, summary, c.Timeout.Seconds())
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return context.DeadlineExceeded
	}
	return nil
}
