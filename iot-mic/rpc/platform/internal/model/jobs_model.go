package model

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// JobStore 在单一事务中完成任务配置、触发或期限管理。
type JobStore struct{ Tx *sql.Tx }

const (
	auditCounts  = "platform.audit_counts"
	purgeExpired = "platform.purge_expired"
	jobColumns   = `id,code,name,handler_key,cron_expr,timezone,enabled,timeout_seconds,max_retries,retry_delay_seconds,overlap_policy,next_run_at`
)

var (
	badJob      = status.Error(codes.InvalidArgument, "任务规则或日志保留参数无效")
	jobConflict = status.Error(codes.FailedPrecondition, "任务状态不允许该操作")
	jobDenied   = status.Error(codes.PermissionDenied, "缺少日志保留权限")
	jobCode     = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)
	jobRequest  = regexp.MustCompile(`^[a-zA-Z0-9_:.-]{1,100}$`)
	jobRunKey   = regexp.MustCompile(`^(manual:[0-9a-f]{64}|scheduled:[0-9]+)$`)
)

// registeredJobs 固定处理器清单，不从任务配置加载命令、SQL 或外部地址。
func registeredJobs() []string { return []string{auditCounts, purgeExpired} }

// jobGrant 写入清理任务或触发清理时，额外核对保留管理权限。
func jobGrant(handler string, retention bool) error {
	if handler == purgeExpired && !retention {
		return jobDenied
	}
	return nil
}

// jobValid 验证调度配置和下一触发时间，历史记录在重新启用或调度时同样复核。
func jobValid(j *pb.JobView, now time.Time) (time.Time, error) {
	if !jobCode.MatchString(j.Code) || strings.TrimSpace(j.Name) == "" || !utf8.ValidString(j.Name) || utf8.RuneCountInString(j.Name) > 100 || strings.IndexFunc(j.Name, unicode.IsControl) >= 0 ||
		!slices.Contains(registeredJobs(), j.HandlerKey) || j.TimeoutSeconds < 1 || j.TimeoutSeconds > 86400 || j.MaxRetries < 0 || j.MaxRetries > 10 ||
		j.RetryDelaySeconds < 1 || j.RetryDelaySeconds > 86400 || (j.OverlapPolicy != "queue" && j.OverlapPolicy != "skip") {
		return time.Time{}, badJob
	}
	next, err := NextJobTime(j.CronExpr, j.Timezone, now)
	if err != nil {
		return time.Time{}, badJob
	}
	return next, nil
}

// jobDefinition 使用与 V2 一致的缺省值，显式传入零值时不得自动补齐。
func jobDefinition(code, name, handler, expr, zone, policy string, timeout, retries, delay *int32) *pb.JobView {
	j := &pb.JobView{Code: code, Name: name, HandlerKey: handler, CronExpr: expr, Timezone: zone, OverlapPolicy: policy, TimeoutSeconds: 300, RetryDelaySeconds: 60}
	if zone == "" {
		j.Timezone = "Asia/Shanghai"
	}
	if policy == "" {
		j.OverlapPolicy = "skip"
	}
	if timeout != nil {
		j.TimeoutSeconds = *timeout
	}
	if retries != nil {
		j.MaxRetries = *retries
	}
	if delay != nil {
		j.RetryDelaySeconds = *delay
	}
	return j
}

// jobScan 读取可空的下一次触发时间，统一以 Unix 秒展示。
func jobScan(row interface{ Scan(...any) error }) (*pb.JobView, error) {
	j := &pb.JobView{}
	var at sql.NullTime
	if err := row.Scan(&j.Id, &j.Code, &j.Name, &j.HandlerKey, &j.CronExpr, &j.Timezone, &j.Enabled, &j.TimeoutSeconds, &j.MaxRetries, &j.RetryDelaySeconds, &j.OverlapPolicy, &at); err != nil {
		return nil, err
	}
	if at.Valid {
		sec := at.Time.Unix()
		j.NextRunAt = &sec
	}
	return j, nil
}

// lockJob 管理操作和调度器均先锁定任务定义，再检查执行记录。
func (s JobStore) lockJob(ctx context.Context, id *int64) (*pb.JobView, error) {
	if id == nil {
		return nil, badJob
	}
	return jobScan(s.Tx.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM platform.sys_job WHERE id=$1 FOR UPDATE", *id))
}

// List 按编码或名称的字面子串分页，不将搜索词解释为通配符。
func (s JobStore) List(ctx context.Context, in *pb.JobPage) (*pb.JobList, error) {
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 || utf8.RuneCountInString(in.Keyword) > 128 || strings.IndexByte(in.Keyword, 0) >= 0 {
		return nil, badJob
	}
	const source = ` FROM platform.sys_job WHERE ($1::boolean IS NULL OR enabled=$1)
 AND ($2::text='' OR strpos(lower(name),lower($2))>0 OR strpos(lower(code),lower($2))>0)`
	out := &pb.JobList{Handlers: registeredJobs()}
	if err := s.Tx.QueryRowContext(ctx, "SELECT count(*)"+source, in.Enabled, in.Keyword).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := s.Tx.QueryContext(ctx, "SELECT "+jobColumns+source+" ORDER BY code,id LIMIT $3 OFFSET $4", in.Enabled, in.Keyword, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		j, err := jobScan(rows)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, j)
	}
	return out, rows.Err()
}

// Create 新建任务始终停用，启用必须另行调用控制入口。
func (s JobStore) Create(ctx context.Context, in *pb.JobCreate) (*pb.JobSaved, error) {
	j := jobDefinition(in.Code, in.Name, in.HandlerKey, in.CronExpr, in.Timezone, in.OverlapPolicy, in.TimeoutSeconds, in.MaxRetries, in.RetryDelaySeconds)
	if err := jobGrant(j.HandlerKey, in.CanManageRetention); err != nil {
		return nil, err
	}
	if _, err := jobValid(j, time.Now()); err != nil {
		return nil, err
	}
	id := idgen.Platform()
	_, err := s.Tx.ExecContext(ctx, `INSERT INTO platform.sys_job(id,code,name,handler_key,cron_expr,timezone,timeout_seconds,max_retries,retry_delay_seconds,overlap_policy,created_by,updated_by)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)`, id, j.Code, j.Name, j.HandlerKey, j.CronExpr, j.Timezone, j.TimeoutSeconds, j.MaxRetries, j.RetryDelaySeconds, j.OverlapPolicy, in.ActorId)
	if err != nil {
		return nil, err
	}
	return &pb.JobSaved{Id: id, ChangedFields: []string{"code", "name", "handler_key", "cron_expr", "timezone", "timeout_seconds", "max_retries", "retry_delay_seconds", "overlap_policy"}}, nil
}

// Update 修改前确认任务已停用且无在途尝试，防止重试执行被替换的处理器。
func (s JobStore) Update(ctx context.Context, in *pb.JobUpdate) (*pb.JobSaved, error) {
	old, err := s.lockJob(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if err = jobGrant(old.HandlerKey, in.CanManageRetention); err != nil {
		return nil, err
	}
	if err = jobGrant(in.HandlerKey, in.CanManageRetention); err != nil {
		return nil, err
	}
	if old.Enabled {
		return nil, jobConflict
	}
	var pending bool
	if err = s.Tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM platform.sys_job_log WHERE job_id=$1 AND status IN ('running','queued'))", old.Id).Scan(&pending); err != nil {
		return nil, err
	}
	if pending {
		return nil, jobConflict
	}
	j := jobDefinition(old.Code, in.Name, in.HandlerKey, in.CronExpr, in.Timezone, in.OverlapPolicy, in.TimeoutSeconds, in.MaxRetries, in.RetryDelaySeconds)
	if _, err = jobValid(j, time.Now()); err != nil {
		return nil, err
	}
	out := &pb.JobSaved{Id: old.Id}
	// 仅把实际变化的字段名交给网关审计。
	add := func(changed bool, key string) {
		if changed {
			out.ChangedFields = append(out.ChangedFields, key)
		}
	}
	add(j.Name != old.Name, "name")
	add(j.HandlerKey != old.HandlerKey, "handler_key")
	add(j.CronExpr != old.CronExpr, "cron_expr")
	add(j.Timezone != old.Timezone, "timezone")
	add(j.TimeoutSeconds != old.TimeoutSeconds, "timeout_seconds")
	add(j.MaxRetries != old.MaxRetries, "max_retries")
	add(j.RetryDelaySeconds != old.RetryDelaySeconds, "retry_delay_seconds")
	add(j.OverlapPolicy != old.OverlapPolicy, "overlap_policy")
	if len(out.ChangedFields) == 0 {
		return out, nil
	}
	_, err = s.Tx.ExecContext(ctx, `UPDATE platform.sys_job SET name=$2,handler_key=$3,cron_expr=$4,timezone=$5,timeout_seconds=$6,max_retries=$7,retry_delay_seconds=$8,overlap_policy=$9,updated_by=$10,updated_at=clock_timestamp() WHERE id=$1`, old.Id, j.Name, j.HandlerKey, j.CronExpr, j.Timezone, j.TimeoutSeconds, j.MaxRetries, j.RetryDelaySeconds, j.OverlapPolicy, in.ActorId)
	return out, err
}

// Switch 停用时关闭排队尝试，已开始的尝试可以结束，停用期间不安排重试。
func (s JobStore) Switch(ctx context.Context, in *pb.JobSwitch) (*pb.JobSaved, error) {
	if in.Enabled == nil {
		return nil, badJob
	}
	j, err := s.lockJob(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if err = jobGrant(j.HandlerKey, in.CanManageRetention); err != nil {
		return nil, err
	}
	var next *time.Time
	if *in.Enabled {
		v, err := jobValid(j, time.Now())
		if err != nil {
			return nil, err
		}
		next = &v
	}
	out := &pb.JobSaved{Id: j.Id}
	if j.Enabled == *in.Enabled && (*in.Enabled == (j.NextRunAt != nil)) {
		return out, nil
	}
	if !*in.Enabled {
		if err = s.skipQueued(ctx, j.Id); err != nil {
			return nil, err
		}
	}
	_, err = s.Tx.ExecContext(ctx, `UPDATE platform.sys_job SET enabled=$2,next_run_at=$3,updated_by=$4,updated_at=clock_timestamp() WHERE id=$1`, j.Id, *in.Enabled, next, in.ActorId)
	out.ChangedFields = []string{"enabled", "next_run_at"}
	return out, err
}

// Trigger 任务行锁下按操作人和请求号幂等登记，日志不保存外部请求原文。
func (s JobStore) Trigger(ctx context.Context, in *pb.JobTrigger) (*pb.JobTriggered, error) {
	if !jobRequest.MatchString(in.RequestId) {
		return nil, badJob
	}
	j, err := s.lockJob(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if err = jobGrant(j.HandlerKey, in.CanManageRetention); err != nil {
		return nil, err
	}
	if !j.Enabled {
		return nil, jobConflict
	}
	if _, err = jobValid(j, time.Now()); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("manual:%x", sha256.Sum256([]byte(fmt.Sprintf("%d:%s", in.ActorId, in.RequestId))))
	out := &pb.JobTriggered{RunKey: key}
	// 允许首条失败尝试先到期，仍保留的重试记录继续保护同一请求的幂等性。
	err = s.Tx.QueryRowContext(ctx, "SELECT id,status FROM platform.sys_job_log WHERE job_id=$1 AND run_key=$2 ORDER BY attempt LIMIT 1", j.Id, key).Scan(&out.Id, &out.Status)
	if err == nil {
		return out, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	return s.enqueue(ctx, j, key, "manual", nil)
}

// Logs 每条尝试单独显示，拒绝把不受信任的历史摘要或运行标识传出。
func (s JobStore) Logs(ctx context.Context, in *pb.JobLogPage) (*pb.JobLogList, error) {
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 || in.RunKey != "" && !jobRunKey.MatchString(in.RunKey) {
		return nil, badJob
	}
	switch in.Status {
	case "", "queued", "running", "skipped", "success", "failed", "timeout":
	default:
		return nil, badJob
	}
	const source = ` FROM platform.sys_job_log WHERE ($1::bigint IS NULL OR job_id=$1) AND ($2::text='' OR run_key=$2) AND ($3::text='' OR status=$3)`
	out := &pb.JobLogList{}
	if err := s.Tx.QueryRowContext(ctx, "SELECT count(*)"+source, in.JobId, in.RunKey, in.Status).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := s.Tx.QueryContext(ctx, `SELECT id,job_id,run_key,attempt,trigger_type,status,floor(extract(epoch FROM scheduled_at))::bigint,
 floor(extract(epoch FROM started_at))::bigint,floor(extract(epoch FROM finished_at))::bigint,
 floor(extract(epoch FROM expires_at))::bigint,coalesce(summary,'')`+source+" ORDER BY scheduled_at DESC,id DESC LIMIT $4 OFFSET $5",
		in.JobId, in.RunKey, in.Status, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		row := &pb.JobLogView{}
		if err = rows.Scan(&row.Id, &row.JobId, &row.RunKey, &row.Attempt, &row.TriggerType, &row.Status, &row.ScheduledAt, &row.StartedAt, &row.FinishedAt, &row.ExpiresAt, &row.Summary); err != nil {
			return nil, err
		}
		if !jobRunKey.MatchString(row.RunKey) {
			row.RunKey = ""
		}
		if !jobSummary.MatchString(row.Summary) {
			row.Summary = ""
		}
		out.Items = append(out.Items, row)
	}
	return out, rows.Err()
}
