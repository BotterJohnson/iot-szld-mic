package logic

import (
	"context"
	"database/sql"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetMenuStatusLogic 负责启停菜单。
type SetMenuStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSetMenuStatusLogic 为本次启停菜单绑定请求上下文。
func NewSetMenuStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetMenuStatusLogic {
	return &SetMenuStatusLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// SetMenuStatus 启停菜单，按操作者当前权限校验目标入口。
func (l *SetMenuStatusLogic) SetMenuStatus(in *pb.MenuAdminStatusRequest) (*pb.MenuAdminWriteReply, error) {
	if in.Enabled == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少启停状态")
	}
	out := &pb.MenuAdminWriteReply{Id: in.Id}
	// 在同一事务完成授权复核、启停菜单与变更记录。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "menu.status", in.Client, func(tx *sql.Tx) error {
		var err error
		out.Change, err = setMenuEnabled(l.ctx, tx, in.ActorId, in.Client, in.Id, *in.Enabled)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
