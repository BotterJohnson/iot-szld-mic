package logic

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	opsBad         = status.Error(codes.InvalidArgument, "设备运维参数错误")
	opsDenied      = status.Error(codes.PermissionDenied, "无设备运维权限")
	opsMissing     = status.Error(codes.NotFound, "设备运维资源不存在")
	opsUnavailable = status.Error(codes.Unavailable, "运维服务暂不可用")
	opsRequestID   = regexp.MustCompile("^[a-zA-Z0-9_:.\\-]{1,100}$")
)

// opsError 按固定分类映射服务错误，避免泄露设备号、文件、网关原文或 SQL。
func opsError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return opsMissing
	case errors.Is(err, model.ErrOpsConflict):
		return status.Error(codes.FailedPrecondition, "运维记录冲突或设备能力不足")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "运维服务超时")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "运维请求已取消")
	default:
		return opsUnavailable
	}
}

// opsTx 只读查询使用同一快照，写入依靠设备行锁或故障单行锁串行决策。
func opsTx[T any](ctx context.Context, s *svc.ServiceContext, read bool, run func(model.Operations) (*T, error)) (*T, error) {
	if s == nil || s.DB == nil {
		return nil, opsUnavailable
	}
	opts := &sql.TxOptions{}
	if read {
		opts.ReadOnly = true
		opts.Isolation = sql.LevelRepeatableRead
	}
	tx, err := s.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, opsError(err)
	}
	defer tx.Rollback()
	result, err := run(model.Operations{Tx: tx})
	if err != nil {
		return nil, opsError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, opsError(err)
	}
	return result, nil
}

// opsDevice 先核验本次动作对应的设备授权；读不到设备和无权限不区分。
func opsDevice[T any](ctx context.Context, s *svc.ServiceContext, a *pb.DeviceAccess, id int64, read bool, run func(model.Operations) (*T, error)) (*T, error) {
	if !model.CanAccess(a, id) {
		return nil, opsMissing
	}
	// 只有在档设备可参与运维，空列表不能掩盖未建档或已删除的设备。
	return opsTx(ctx, s, read, func(o model.Operations) (*T, error) {
		var exists bool
		if err := o.Tx.QueryRowContext(ctx, "SELECT true FROM device.device WHERE id=$1", id).Scan(&exists); err != nil {
			return nil, err
		}
		return run(o)
	})
}

// opsPage 将运维列表单页限制在一百条以内。
func opsPage(page, size int32) bool { return page > 0 && size > 0 && size <= 100 }

// opsText 对设备文本和维修记录进行长度、编码和空内容校验。
func opsText(s string, limit int) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= limit && !strings.ContainsRune(s, 0)
}

// opsTime 校验接收时间，并使用 PostgreSQL 可保留的微秒精度区分毫秒内事件。
func opsTime(ms int64, sequence int32) (time.Time, bool) {
	if ms <= 0 || ms > time.Now().Add(time.Minute).UnixMilli() || sequence < 0 || sequence > 999 {
		return time.Time{}, false
	}
	return time.UnixMilli(ms).Add(time.Duration(sequence) * time.Microsecond), true
}

// samplePolicy 只对未配置项使用默认值，错误的保留期不能静默生效。
func samplePolicy() (time.Duration, time.Duration, error) {
	// 统一解析采样和保留参数，按配置单位限制合法范围。
	number := func(name string, fallback, limit int) (int, error) {
		val := os.Getenv(name)
		if val == "" {
			return fallback, nil
		}
		n, err := strconv.Atoi(val)
		if err != nil || n < 1 || n > limit {
			return 0, opsUnavailable
		}
		return n, nil
	}
	sample, err := number("IOT_HEARTBEAT_SAMPLE_SECONDS", 300, 86400)
	if err != nil {
		return 0, 0, err
	}
	days, err := number("IOT_HEARTBEAT_RETENTION_DAYS", 30, 3650)
	return time.Duration(sample) * time.Second, time.Duration(days) * 24 * time.Hour, err
}

// validRunState 开机时需提供幂等标识，仅更新协议值时不能伪造使用时段。
func validRunState(s *pb.OpsRunState) bool {
	if s == nil || s.GetReportedSeconds() < 0 {
		return false
	}
	switch s.UsageState {
	case "using":
		return opsText(s.EventId, 128)
	case "idle", "unknown":
		return true
	case "":
		return s.RawRunStatus != nil || s.ModeValue != nil || s.FrequencyHz != nil || s.ReportedSeconds != nil || s.Light != nil || s.Sound != nil
	default:
		return false
	}
}

// saveOpsEvent 同一事务里写入可信上报、快照、采样与运行时段。
func saveOpsEvent(ctx context.Context, s *svc.ServiceContext, e model.OpsEvent) (*pb.OpsEventResult, error) {
	if !opsText(e.No, 128) || (!e.Heartbeat || e.State != nil) && !validRunState(e.State) {
		return nil, opsBad
	}
	// 写入任一环节失败均回滚，不把失败事件标为已应用。
	result, err := opsTx(ctx, s, false, func(o model.Operations) (*model.RecordedEvent, error) {
		return o.Record(ctx, e)
	})
	if err != nil {
		return nil, err
	}
	if result.HeartbeatDevice != nil {
		s.PublishHeartbeat(ctx, *result.HeartbeatDevice, e.At)
	}
	return &pb.OpsEventResult{Applied: result.Applied}, nil
}

// validReceipt 只有真实应答可以携带应答时间，超时也必须有已发出证据。
func validReceipt(r *pb.OpsReceipt) bool {
	if !opsText(r.GetDeviceNo(), 128) || !opsRequestID.MatchString(r.GetRequestId()) {
		return false
	}
	if r.SentAtMs != nil {
		if _, ok := opsTime(*r.SentAtMs, 0); !ok {
			return false
		}
	}
	if r.Status == "ack" {
		if _, ok := opsTime(r.GetAckAtMs(), 0); !ok {
			return false
		}
		return r.SentAtMs != nil && r.GetAckAtMs() >= r.GetSentAtMs()
	}
	return r.AckAtMs == nil && (r.Status == "failed" || (r.Status == "sent" || r.Status == "timeout") && r.SentAtMs != nil)
}
