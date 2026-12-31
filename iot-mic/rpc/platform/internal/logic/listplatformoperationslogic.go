package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPlatformOperationsLogic 处理检索操作审计请求。
type ListPlatformOperationsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPlatformOperationsLogic 绑定本次请求和服务依赖。
func NewListPlatformOperationsLogic(ctx context.Context, s *svc.ServiceContext) *ListPlatformOperationsLogic {
	return &ListPlatformOperationsLogic{ctx: ctx, svcCtx: s}
}

// ListPlatformOperations 检索操作审计。
func (l *ListPlatformOperationsLogic) ListPlatformOperations(in *pb.PlatformOperationQuery) (*pb.PlatformOperationList, error) {
	if in.GetActorId() <= 0 {
		return nil, observeDenied
	}
	f := model.AuditFilter{Client: in.Client, User: in.UserId, Request: in.RequestId, Result: in.Result, From: in.FromMs, Until: in.UntilMs, Page: in.Page, Size: in.PageSize}
	if !validAuditFilter(f) || in.Action != "" && !operationCode.MatchString(in.Action) {
		return nil, observeInvalid
	}
	var out *pb.PlatformOperationList
	// 同一快照读取总数和分页，空页仍保留原筛选结果总数。
	err := svc.WithTx(l.ctx, l.svcCtx, true, func(tx *sql.Tx) error {
		var err error
		out, err = f.Operations(l.ctx, tx, in.DeviceId, in.Action)
		return err
	})
	if err != nil {
		return nil, auditUnavailable
	}

	return out, nil
}
