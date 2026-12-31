package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// jobRPC 要求真实管理主体，将只读查询和配置写入各自限定在同一事务。
func jobRPC[Req, Reply any](ctx context.Context, s *svc.ServiceContext, actor int64, input *Req, readOnly bool, call func(model.JobStore, context.Context, *Req) (*Reply, error)) (*Reply, error) {
	if actor <= 0 || input == nil {
		return nil, status.Error(codes.PermissionDenied, "缺少任务操作主体")
	}
	var out *Reply
	// 固定绑定一个业务方法，客户端不提供操作名。
	err := svc.WithTx(ctx, s, readOnly, func(tx *sql.Tx) error {
		var err error
		out, err = call(model.JobStore{Tx: tx}, ctx, input)
		return err
	})
	if err == nil {
		return out, nil
	}
	if _, ok := status.FromError(err); ok {
		return nil, err
	}
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, status.Error(codes.NotFound, "任务不存在")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return nil, status.FromContextError(err).Err()
	case errors.As(err, &pg) && (pg.Code == "23505" || pg.Code == "23514" || pg.Code == "40001" || pg.Code == "40P01"):
		return nil, status.Error(codes.FailedPrecondition, "任务定义或运行状态冲突")
	default:
		return nil, status.Error(codes.Unavailable, "任务服务暂不可用")
	}
}
