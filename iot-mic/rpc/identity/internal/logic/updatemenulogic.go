package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
)

// UpdateMenuLogic 负责编辑菜单。
type UpdateMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewUpdateMenuLogic 为本次编辑菜单绑定请求上下文。
func NewUpdateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMenuLogic {
	return &UpdateMenuLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// UpdateMenu 编辑菜单，按操作者当前权限校验目标入口。
func (l *UpdateMenuLogic) UpdateMenu(in *pb.MenuAdminUpdateMenuRequest) (*pb.MenuAdminWriteReply, error) {
	out := &pb.MenuAdminWriteReply{Id: in.Id}
	// 在同一事务完成授权复核、编辑菜单与变更记录。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "menu.update", in.Client, func(tx *sql.Tx) error {
		var err error
		out.Change, err = editMenu(l.ctx, tx, in)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
