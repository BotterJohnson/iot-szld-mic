package model

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// AuditFilter 绑定两个日志入口共用的筛选参数，设备和动作仅用于操作日志。
type AuditFilter struct {
	Client, Request, Result string
	User                    *int64
	From, Until             *int64
	Page, Size              int32
}

const auditWhere = ` WHERE ($1::text='' OR client=$1) AND ($2::bigint IS NULL OR user_id=$2)
 AND ($3::text='' OR request_id=$3) AND ($4::text='' OR result=$4)
 AND ($5::timestamptz IS NULL OR occurred_at >= $5) AND ($6::timestamptz IS NULL OR occurred_at < $6)`

// auditTime 将毫秒时间转换为绑定的数据库时间，省略时不设置界限。
func auditTime(v *int64) *time.Time {
	if v == nil {
		return nil
	}
	t := time.UnixMilli(*v)
	return &t
}

// auditArgs 按固定顺序绑定参数，避免将外部筛选拼进 SQL。
func (f AuditFilter) auditArgs() []any {
	return []any{f.Client, f.User, f.Request, f.Result, auditTime(f.From), auditTime(f.Until)}
}

// auditMillis 保留未设置到期日的状态。
func auditMillis(v *time.Time) *int64 {
	if v == nil {
		return nil
	}
	n := v.UnixMilli()
	return &n
}

var auditTrace = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
var auditCode = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.]{0,127}$`)

// auditSafe 历史记录中的非标准标识不向外透传。
func auditSafe(re *regexp.Regexp, raw string) string {
	if re.MatchString(raw) {
		return raw
	}
	return ""
}

// Logins 仅在授权下读取来源，禁止查询账号提示和历史原因原文。
func (f AuditFilter) Logins(ctx context.Context, tx *sql.Tx, withSource bool) (*pb.PlatformLoginList, error) {
	out := &pb.PlatformLoginList{}
	args := f.auditArgs()
	const source = " FROM platform.sys_login_log" + auditWhere
	if err := tx.QueryRowContext(ctx, "SELECT count(*)"+source, args...).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,client,user_id,coalesce(request_id,''),result,occurred_at,expires_at,
 CASE WHEN $7 THEN coalesce(source_network::text,'') ELSE '' END`+source+` ORDER BY occurred_at DESC,id DESC LIMIT $8 OFFSET $9`, append(args, withSource, f.Size, int64(f.Page-1)*int64(f.Size))...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item := &pb.PlatformLoginItem{}
		var at time.Time
		var expiry *time.Time
		if err = rows.Scan(&item.Id, &item.Client, &item.UserId, &item.RequestId, &item.Result, &at, &expiry, &item.SourceNetwork); err != nil {
			return nil, err
		}
		item.OccurredAtMs = at.UnixMilli()
		item.ExpiresAtMs = auditMillis(expiry)
		item.RequestId = auditSafe(auditTrace, item.RequestId)
		out.Items = append(out.Items, item)
	}
	return out, rows.Err()
}

// Operations 只读取变更字段数量，返回受控的计数摘要，不读取原始差异及失败描述。
func (f AuditFilter) Operations(ctx context.Context, tx *sql.Tx, device *int64, action string) (*pb.PlatformOperationList, error) {
	out := &pb.PlatformOperationList{}
	args := append(f.auditArgs(), device, action)
	const source = " FROM platform.sys_operation_log" + auditWhere + ` AND ($7::bigint IS NULL OR device_id=$7) AND ($8::text='' OR action=$8)`
	if err := tx.QueryRowContext(ctx, "SELECT count(*)"+source, args...).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,client,user_id,coalesce(request_id,''),result,occurred_at,expires_at,
 action,resource_type,resource_id,device_id,coalesce(cardinality(changed_fields),0)`+source+` ORDER BY occurred_at DESC,id DESC LIMIT $9 OFFSET $10`, append(args, f.Size, int64(f.Page-1)*int64(f.Size))...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item := &pb.PlatformOperationItem{}
		var at time.Time
		var expiry *time.Time
		var fields int
		if err = rows.Scan(&item.Id, &item.Client, &item.UserId, &item.RequestId, &item.Result, &at, &expiry, &item.Action, &item.ResourceType, &item.ResourceId, &item.DeviceId, &fields); err != nil {
			return nil, err
		}
		item.OccurredAtMs = at.UnixMilli()
		item.ExpiresAtMs = auditMillis(expiry)
		item.RequestId = auditSafe(auditTrace, item.RequestId)
		item.Action = auditSafe(auditCode, item.Action)
		item.ResourceType = auditSafe(auditCode, item.ResourceType)
		item.Summary = fmt.Sprintf("变更字段 %d 项", fields)
		out.Items = append(out.Items, item)
	}
	return out, rows.Err()
}
