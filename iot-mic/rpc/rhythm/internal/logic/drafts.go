package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// draftActor 禁止缺少受信主体的内部调用，具体读写权限由网关使用固定动作核验。
func draftActor[Req any](in *Req, actor int64) error {
	if in == nil {
		return status.Error(codes.InvalidArgument, "缺少律动请求")
	}
	if actor <= 0 {
		return status.Error(codes.PermissionDenied, "缺少律动操作主体")
	}
	return nil
}

// draftCall 只读目录和分页采用一致快照，写入先在事务中锁定版本，提交完成才返回新主键。
func draftCall[Req, Reply any](ctx context.Context, s *svc.ServiceContext, actor int64, in *Req, read bool, run func(model.Drafts, context.Context, *Req) (*Reply, error)) (*Reply, error) {
	if err := draftActor(in, actor); err != nil {
		return nil, err
	}
	if s == nil || s.DB == nil {
		return nil, status.Error(codes.Unavailable, "律动数据库未连接")
	}
	opts := &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	if read {
		opts = &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}
	}
	tx, err := s.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, draftError(err)
	}
	defer tx.Rollback()
	out, err := run(model.Drafts{Tx: tx, Validate: s.ValidateRhythmRefs}, ctx, in)
	if err != nil {
		return nil, draftError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, draftError(err)
	}
	return out, nil
}

// draftError 透传业务校验结果，存储错误仅映射固定错误码，不暴露数据库消息及用户输入。
func draftError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		return status.Error(codes.NotFound, "未找到版本或关联内容")
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err).Err()
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return status.Error(codes.AlreadyExists, "版本号或目录内编码重复")
		case "23503", "23514", "40P01", "40001", "P0001":
			return status.Error(codes.FailedPrecondition, "律动版本或关联状态冲突")
		case "22001", "22003":
			return status.Error(codes.InvalidArgument, "律动字段超出允许范围")
		}
	}
	return status.Error(codes.Unavailable, "律动存储暂不可用")
}
