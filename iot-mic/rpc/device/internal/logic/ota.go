package logic

import (
	"context"
	"database/sql"
	"errors"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// otaCall 每个操作复用一个事务，业务校验失败或写入不完整时回滚。
func otaCall[In, Out any](ctx context.Context, s *svc.ServiceContext, in *In, fn func(model.OtaStore, context.Context, *In) (*Out, error)) (*Out, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少升级请求")
	}
	if s == nil || s.DB == nil {
		return nil, status.Error(codes.Unavailable, "升级服务不可用")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, otaError(err)
	}
	defer tx.Rollback()
	out, err := fn(model.OtaStore{Tx: tx, Identity: s.Identity}, ctx, in)
	if err != nil {
		return nil, otaError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, otaError(err)
	}
	return out, nil
}

// otaError 屏蔽数据库错误和内部依赖的细节。
func otaError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "升级资源不存在")
	case errors.As(err, &pg) && pg.Code == "23505":
		return status.Error(codes.AlreadyExists, "版本或传输已存在")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Unavailable, "升级服务不可用")
	}
}
