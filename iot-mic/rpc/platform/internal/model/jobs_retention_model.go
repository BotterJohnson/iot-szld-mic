package model

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// retentionSource 表名和基准时间列只可由内部清单选择，任务必须有明确的结束时刻。
func retentionSource(kind string) (table, column string, err error) {
	switch kind {
	case "login":
		return "platform.sys_login_log", "occurred_at", nil
	case "operation":
		return "platform.sys_operation_log", "occurred_at", nil
	case "job":
		return "platform.sys_job_log", "finished_at", nil
	default:
		return "", "", badJob
	}
}

// Preview 只按明确的保留天数统计影响范围，不在预览时记录任何清理计划。
func (s JobStore) Preview(ctx context.Context, in *pb.RetentionQuery) (*pb.RetentionCounts, error) {
	table, column, err := retentionSource(in.Kind)
	if err != nil || in.Days < 1 || in.Days > 36500 {
		return nil, badJob
	}
	out := &pb.RetentionCounts{}
	err = s.Tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE expires_at IS NULL),
 count(*) FILTER (WHERE expires_at IS NULL AND `+column+` + make_interval(days=>$1) <= statement_timestamp()),
 count(*) FILTER (WHERE expires_at <= statement_timestamp())
 FROM `+table+" WHERE "+column+" IS NOT NULL", in.Days).Scan(&out.Unset, &out.WouldExpire, &out.Expired)
	return out, err
}

// Apply 仅补齐没有保留期限的已结束记录，不通过参数覆盖已有清理时间。
func (s JobStore) Apply(ctx context.Context, in *pb.RetentionApply) (*pb.RetentionBatch, error) {
	table, column, err := retentionSource(in.Kind)
	if err != nil || !in.Confirmed || in.Days < 1 || in.Days > 36500 || in.Limit < 1 || in.Limit > 1000 {
		return nil, badJob
	}
	result, err := s.Tx.ExecContext(ctx, `WITH selected AS (SELECT id FROM `+table+` WHERE expires_at IS NULL AND `+column+` IS NOT NULL
 ORDER BY `+column+`,id LIMIT $1 FOR UPDATE SKIP LOCKED)
 UPDATE `+table+` target SET expires_at=target.`+column+`+make_interval(days=>$2)
 FROM selected WHERE target.id=selected.id AND target.expires_at IS NULL`, in.Limit, in.Days)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	return &pb.RetentionBatch{Affected: n}, err
}

// Purge 每次只按一种日志类别、已确认的到期时间清理一批，数据库时钟为准。
func (s JobStore) Purge(ctx context.Context, in *pb.RetentionPurge) (*pb.RetentionBatch, error) {
	table, column, err := retentionSource(in.Kind)
	if err != nil || !in.Confirmed || in.Limit < 1 || in.Limit > 1000 {
		return nil, badJob
	}
	result, err := s.Tx.ExecContext(ctx, `WITH selected AS (SELECT id FROM `+table+` WHERE expires_at<=statement_timestamp() AND `+column+` IS NOT NULL
 ORDER BY expires_at,id LIMIT $1 FOR UPDATE SKIP LOCKED)
 DELETE FROM `+table+` target USING selected WHERE target.id=selected.id AND target.expires_at<=statement_timestamp()`, in.Limit)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	return &pb.RetentionBatch{Affected: n}, err
}
