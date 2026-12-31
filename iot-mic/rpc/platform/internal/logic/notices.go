package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// noticeCall 每项公告动作使用独立契约。空主体不得查询或写入，存储错误不透传正文或数据库消息。
func noticeCall[Req, Res any](ctx context.Context, s *svc.ServiceContext, actor int64, in *Req, read bool, call func(model.Notices, context.Context, *Req) (*Res, error)) (*Res, error) {
	if in == nil || actor <= 0 {
		return nil, status.Error(codes.PermissionDenied, "缺少公告操作主体")
	}
	var out *Res
	// 写入在提交后返回，列表在一致快照内读取总数、未读与正文。
	err := svc.WithTx(ctx, s, read, func(tx *sql.Tx) error {
		var err error
		out, err = call(model.Notices{Tx: tx}, ctx, in)
		return err
	})
	if err == nil {
		return out, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "公告不可用")
	}
	if _, ok := status.FromError(err); ok {
		return nil, err
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return nil, status.FromContextError(err).Err()
	}
	return nil, status.Error(codes.Unavailable, "公告服务暂不可用")
}
