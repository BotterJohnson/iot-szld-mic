package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
)

// CreateMenuLogic 负责创建菜单。
type CreateMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreateMenuLogic 为本次创建菜单绑定请求上下文。
func NewCreateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMenuLogic {
	return &CreateMenuLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// CreateMenu 创建菜单，按操作者当前权限校验目标入口。
func (l *CreateMenuLogic) CreateMenu(in *pb.MenuAdminCreateMenuRequest) (*pb.MenuAdminWriteReply, error) {
	out := &pb.MenuAdminWriteReply{Id: newID()}
	// 在同一事务完成授权复核、创建菜单与变更记录。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "menu.create", in.Client, func(tx *sql.Tx) error {
		if err := insertMenu(l.ctx, tx, out.Id, in); err != nil {
			return err
		}
		fields := []string{"code", "title", "kind", "enabled"}
		if in.ParentId != nil {
			fields = append(fields, "parentId")
		}
		if in.Route != "" {
			fields = append(fields, "route")
		}
		if in.Icon != "" {
			fields = append(fields, "icon")
		}
		if in.SortOrder != nil {
			fields = append(fields, "sortOrder")
		}
		out.Change = &pb.AdminChange{ChangedFields: fields, Summary: "新增禁用菜单"}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
