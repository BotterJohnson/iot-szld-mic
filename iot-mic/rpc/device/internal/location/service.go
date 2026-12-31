// Package location 在设备服务内管理定位授权、计划、预算及调用记录。
package location

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Store 允许查询和写入共用连接池或同一个上层业务事务。
type Store interface {
	// ExecContext 写入策略、计划和任务状态。
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	// QueryRowContext 读取单行或写入后返回的标识。
	QueryRowContext(context.Context, string, ...any) *sql.Row
	// QueryContext 读取分页数据和到期计划。
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Service 复用设备库连接与内部定位服务。未配置定位渠道时保留只读及策略配置能力。
type Service struct {
	db        Store
	provider  Provider
	automatic bool
	reconcile bool
}

// New 仅使用设备服务的部署配置创建定位渠道，不从浏览器接收地址或令牌。
func New(db *sql.DB) *Service {
	p := internalProvider(os.Getenv("IOT_LOCATION_URL"), os.Getenv("IOT_LOCATION_TOKEN"))
	return &Service{db: db, provider: p, automatic: p != nil && os.Getenv("IOT_LOCATION_AUTO") == "true", reconcile: p != nil && os.Getenv("IOT_LOCATION_RECONCILE") == "true"}
}

// transaction 复用调用者事务或新建读已提交事务，先锁定策略再以新语句核验当月用量。
func (s *Service) transaction(ctx context.Context, run func(*sql.Tx) error) error {
	if tx, ok := s.db.(*sql.Tx); ok {
		return run(tx)
	}
	db, ok := s.db.(*sql.DB)
	if !ok || db == nil {
		return errors.New("定位数据库不可用")
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// 定位按项目约定的北京时间自然日执行，保留原始 Unix 时间值。
var beijing = time.FixedZone("Asia/Shanghai", 8*60*60)

// monthWindow 返回北京时间当月左闭右开的统计边界。
func monthWindow(now time.Time) (time.Time, time.Time) {
	local := now.In(beijing)
	start := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, beijing)
	return start, start.AddDate(0, 1, 0)
}

// nextSchedule 对逾期任务只补发一次，下一次仍按原计划时刻推算。
func nextSchedule(scheduled, now time.Time, days int32) time.Time {
	if scheduled.After(now) {
		return scheduled
	}
	step := int64(days) * 86400
	n := (now.Unix()-scheduled.Unix())/step + 1
	return scheduled.In(beijing).AddDate(0, 0, int(n*int64(days)))
}

// Run 按分钟扫描到期任务。没有渠道或未显式启用调度时不启动后台循环。
func (s *Service) Run(ctx context.Context) {
	if s == nil || (!s.automatic && !s.reconcile) || s.provider == nil {
		return
	}
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	for ctx.Err() == nil {
		if s.reconcile {
			if err := s.reconcilePending(ctx, time.Now().Add(-2*time.Minute)); err != nil && ctx.Err() == nil {
				logx.WithContext(ctx).Errorw("定位回查失败", logx.Field("reason", "location_lookup_unavailable"))
			}
		}
		if s.automatic {
			if err := s.processDue(ctx); err != nil && ctx.Err() == nil {
				logx.WithContext(ctx).Errorw("定位调度失败", logx.Field("reason", "location_dispatch_unavailable"))
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
