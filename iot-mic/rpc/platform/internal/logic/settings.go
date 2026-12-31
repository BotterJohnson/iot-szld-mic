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

// settingCall 使用本次实际会话的操作者，指定动作在同一个数据库事务内完成。
func settingCall[Req, Reply any](ctx context.Context, s *svc.ServiceContext, actor int64, in *Req, readOnly bool, run func(model.Settings, context.Context, *Req) (*Reply, error)) (*Reply, error) {
	if actor <= 0 || in == nil {
		return nil, status.Error(codes.PermissionDenied, "缺少字典或参数操作者")
	}
	var out *Reply
	// 事务提交成功才向网关返回主键及变更字段。
	err := svc.WithTx(ctx, s, readOnly, func(tx *sql.Tx) error {
		var err error
		out, err = run(model.Settings{Tx: tx}, ctx, in)
		return err
	})
	if err != nil {
		return nil, settingError(err)
	}
	return out, nil
}

// settingError 区分业务校验和数据库错误，避免泄露唯一键冲突值及原始参数。
func settingError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "字典或参数不存在")
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return status.FromContextError(err).Err()
	case errors.As(err, &pg) && pg.Code == "23505":
		return status.Error(codes.AlreadyExists, "编码、同类值或参数键已存在")
	case errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "40001" || pg.Code == "40P01"):
		return status.Error(codes.FailedPrecondition, "字典或参数关联冲突")
	default:
		return status.Error(codes.Unavailable, "字典或参数服务不可用")
	}
}
