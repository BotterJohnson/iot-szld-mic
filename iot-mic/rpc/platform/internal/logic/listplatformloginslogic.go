package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPlatformLoginsLogic 处理检索登录审计请求。
type ListPlatformLoginsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPlatformLoginsLogic 绑定本次请求和服务依赖。
func NewListPlatformLoginsLogic(ctx context.Context, s *svc.ServiceContext) *ListPlatformLoginsLogic {
	return &ListPlatformLoginsLogic{ctx: ctx, svcCtx: s}
}

// ListPlatformLogins 检索登录审计。
func (l *ListPlatformLoginsLogic) ListPlatformLogins(in *pb.PlatformLoginQuery) (*pb.PlatformLoginList, error) {
	if in.GetActorId() <= 0 {
		return nil, observeDenied
	}
	f := model.AuditFilter{Client: in.Client, User: in.UserId, Request: in.RequestId, Result: in.Result, From: in.FromMs, Until: in.UntilMs, Page: in.Page, Size: in.PageSize}
	if !validAuditFilter(f) {
		return nil, observeInvalid
	}
	var out *pb.PlatformLoginList
	// 同一快照读取总数和分页，空页仍保留原筛选结果总数。
	err := svc.WithTx(l.ctx, l.svcCtx, true, func(tx *sql.Tx) error {
		var err error
		out, err = f.Logins(l.ctx, tx, in.IncludeSource)
		return err
	})
	if err != nil {
		return nil, auditUnavailable
	}
	for _, item := range out.Items {
		item.SourceNetwork = maskedNetwork(item.SourceNetwork)
	}
	return out, nil
}
