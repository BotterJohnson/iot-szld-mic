package platformjobs

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

var manualRequest = regexp.MustCompile(`^[a-zA-Z0-9_:.-]{1,100}$`)

// validJobInput 校验规则的基本形态，日历和处理器清单由平台统一核验。
func validJobInput(name, key, expr string, timeout, retries, delay *int32) bool {
	return strings.TrimSpace(name) != "" && key != "" && len(expr) > 0 && len(expr) <= 128 &&
		(timeout == nil || *timeout >= 1 && *timeout <= 86400) && (retries == nil || *retries >= 0 && *retries <= 10) && (delay == nil || *delay >= 1 && *delay <= 86400)
}

// jobSaved 变更审计只允许任务字段名，更新主键必须与路径完全一致。
func jobSaved(ctx context.Context, raw string, v *platform.JobSaved, err error) (types.JobSaved, error) {
	var out types.JobSaved
	if err != nil {
		return out, err
	}
	if v == nil || raw == "" && v.Id <= 0 || raw != "" && strconv.FormatInt(v.Id, 10) != raw {
		return out, status.ErrUnavailable
	}
	for _, field := range v.ChangedFields {
		switch field {
		case "code", "name", "handler_key", "cron_expr", "timezone", "timeout_seconds", "max_retries", "retry_delay_seconds", "overlap_policy", "enabled", "next_run_at":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: v.ChangedFields})
	out.Id = strconv.FormatInt(v.Id, 10)
	return out, nil
}

// jobLogKind 只允许三类有保留约定的日志。
func jobLogKind(kind string) bool { return kind == "login" || kind == "operation" || kind == "job" }

// retentionBatch 只审计实际处理过的字段，不向客户端返回内部记录内容。
func retentionBatch(ctx context.Context, v *platform.RetentionBatch, err error, field string, limit int32) (types.RetentionBatch, error) {
	var out types.RetentionBatch
	if err != nil {
		return out, err
	}
	if v == nil || v.Affected < 0 || v.Affected > int64(limit) {
		return out, status.ErrUnavailable
	}
	if v.Affected > 0 {
		middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{field}})
	}
	out.Affected = v.Affected
	return out, nil
}
