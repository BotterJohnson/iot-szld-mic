package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// releaseError 只保留约定的业务状态，不透传触发器原文、缓存地址或外部数据。
func releaseError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "未找到可用的律动版本")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.As(err, &pg) && (pg.Code == "23514" || pg.Code == "23505" || pg.Code == "40001" || pg.Code == "40P01"):
		return status.Error(codes.FailedPrecondition, "律动发布状态冲突")
	default:
		return status.Error(codes.Unavailable, "律动发布服务暂不可用")
	}
}

// releaseTx 写入使用读已提交，在获取发布锁后重新查询默认版。读取固定在同一已提交快照。
func releaseTx[T any](ctx context.Context, s *svc.ServiceContext, readonly bool, run func(*sql.Tx) (*T, error)) (*T, error) {
	if s == nil || s.DB == nil {
		return nil, status.Error(codes.Unavailable, "律动服务不可用")
	}
	opts := &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	if readonly {
		opts = &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}
	}
	tx, err := s.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, releaseError(err)
	}
	defer tx.Rollback()
	result, err := run(tx)
	if err != nil {
		return nil, releaseError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, releaseError(err)
	}
	return result, nil
}

// checkReleaseTarget 区分路径标识缺失与历史零主键，未核验主体不得发起发布操作。
func checkReleaseTarget(in *pb.RhythmReleaseTarget) error {
	if in.GetActorId() <= 0 {
		return status.Error(codes.PermissionDenied, "缺少律动操作者")
	}
	if in.Id == nil {
		return status.Error(codes.InvalidArgument, "缺少律动版本主键")
	}
	return nil
}

// changeRelease 仅在数据库事务明确提交后清除变更影响的目录缓存。
func changeRelease(ctx context.Context, s *svc.ServiceContext, in *pb.RhythmReleaseTarget, run func(model.ReleaseStore, context.Context, int64) (*pb.RhythmReleaseResult, error)) (*pb.RhythmReleaseResult, error) {
	if err := checkReleaseTarget(in); err != nil {
		return nil, err
	}
	// 每个 RPC 绑定自己的模型方法，调用方不能指定后台操作名称。
	result, err := releaseTx(ctx, s, false, func(tx *sql.Tx) (*pb.RhythmReleaseResult, error) {
		return run(model.ReleaseStore{Tx: tx, Validate: s.ValidateRhythmRefs}, ctx, *in.Id)
	})
	if err != nil {
		return nil, err
	}
	model.InvalidatePublished(ctx, s.Cache, result)
	return result, nil
}
