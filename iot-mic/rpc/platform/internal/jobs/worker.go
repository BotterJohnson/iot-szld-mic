// Package jobs 只调度平台已登记的数据库处理器，不接受命令、任意 SQL 或远程目标。
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

// Start 启动有界的任务轮询器，关闭时等待执行事务结束，避免协程继续占用连接池。
func Start(s *svc.ServiceContext) func() {
	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	// 由一个扫描协程派发，最终互斥仍由数据库记录保证。
	workers.Go(func() {
		if s == nil || s.DB == nil {
			return
		}
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		slots := make(chan struct{}, 4)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			ids, err := due(ctx, s)
			if err != nil {
				if ctx.Err() == nil {
					logx.Error("平台任务扫描失败，将在下次轮询复核")
				}
				continue
			}
			for _, id := range ids {
				select {
				case <-ctx.Done():
					return
				case slots <- struct{}{}:
				}
				// 并发上限仅针对不同任务，同一任务只允许一条正在运行的记录。
				workers.Go(func() {
					// 不论是否成功取得运行记录均释放执行槽。
					defer func() { <-slots }()
					run(ctx, s, id)
				})
			}
		}
	})
	// 停机可重复调用。
	return func() { cancel(); workers.Wait() }
}

// due 获取一批候选主键，扫描不持有写锁。
func due(parent context.Context, s *svc.ServiceContext) ([]int64, error) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	var ids []int64
	// 用独立短快照读取排队、到期和恢复候选。
	err := svc.WithTx(ctx, s, true, func(tx *sql.Tx) error {
		var err error
		ids, err = (model.JobStore{Tx: tx}).DueJobs(ctx)
		return err
	})
	return ids, err
}

// run 领取、执行、失败结算分别提交，崩溃后可从 running 记录恢复。
func run(parent context.Context, s *svc.ServiceContext, id int64) {
	var c *model.JobClaim
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	// 领取事务必须先于处理器启动提交。
	err := svc.WithTx(ctx, s, false, func(tx *sql.Tx) error {
		var err error
		c, err = (model.JobStore{Tx: tx}).ClaimJob(ctx, id)
		return err
	})
	cancel()
	if err != nil {
		if parent.Err() == nil {
			logx.Error("平台任务领取失败")
		}
		return
	}
	if c == nil {
		return
	}
	exec, stop := context.WithTimeout(parent, c.Timeout)
	err = execute(exec, s, c)
	timedOut := errors.Is(err, context.DeadlineExceeded) || errors.Is(exec.Err(), context.DeadlineExceeded)
	stop()
	if err == nil {
		return
	}
	// 不把处理器错误原文或数据库细节放入日志，单独的短事务只记录分类。
	finish, closeFinish := context.WithTimeout(context.WithoutCancel(parent), 3*time.Second)
	defer closeFinish()
	// 结算事务重查运行状态，已恢复或已提交的尝试不重复结算。
	if err = svc.WithTx(finish, s, false, func(tx *sql.Tx) error {
		return (model.JobStore{Tx: tx}).FailJob(finish, c, timedOut)
	}); err != nil {
		logx.Error("平台任务失败结算未确认，待调度器超时复核")
	}
}

// execute 处理器异常会先回滚事务，再按失败分类安排重试，不能影响调度主循环。
func execute(ctx context.Context, s *svc.ServiceContext, c *model.JobClaim) (err error) {
	// 不记录异常值，避免泄漏输入和连接信息。
	defer func() {
		if recover() != nil {
			err = errors.New("任务处理器异常")
		}
	}()
	// 工作结果与成功标记共用一个事务。
	return svc.WithTx(ctx, s, false, func(tx *sql.Tx) error {
		return (model.JobStore{Tx: tx}).ExecuteJob(ctx, c)
	})
}
