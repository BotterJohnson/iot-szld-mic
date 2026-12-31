package logic

import (
	"context"
	"database/sql"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// UpdateRoleLogic 修改角色编码、名称及说明。
type UpdateRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewUpdateRoleLogic 绑定当前请求上下文与身份服务依赖。
func NewUpdateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 修改角色编码、名称及说明。
func (l *UpdateRoleLogic) UpdateRole(in *pb.RoleAdminUpdateRequest) (*pb.RoleAdminResult, error) {
	if !validRoleText(in.Code, in.Name, in.GetDescription()) {
		return nil, status.Error(codes.InvalidArgument, "无效角色信息")
	}
	change := &pb.AdminChange{Summary: "角色资料未变化"}
	// 更新基础字段前校验授权上限，不能借角色编辑修改范围或启停状态。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "role.update", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
			return err
		}
		var code, name, description bool
		if err := tx.QueryRowContext(l.ctx, `SELECT code<>$3,name<>$4,
        $5::text IS NOT NULL AND description IS DISTINCT FROM NULLIF($5,'')
        FROM identity.sys_role WHERE client=$1 AND id=$2 FOR UPDATE`, in.Client, in.Id, in.Code, in.Name, in.Description).Scan(&code, &name, &description); err != nil {
			return err
		}
		if code {
			change.ChangedFields = append(change.ChangedFields, "code")
		}
		if name {
			change.ChangedFields = append(change.ChangedFields, "name")
		}
		if description {
			change.ChangedFields = append(change.ChangedFields, "description")
		}
		if len(change.ChangedFields) == 0 {
			return nil
		}
		change.Summary = fmt.Sprintf("角色资料更新%d项", len(change.ChangedFields))
		_, err := tx.ExecContext(l.ctx, `UPDATE identity.sys_role SET code=$3,name=$4,
        description=CASE WHEN $5::text IS NULL THEN description ELSE NULLIF($5,'') END,
        updated_by=$6,updated_at=now() WHERE client=$1 AND id=$2`, in.Client, in.Id, in.Code, in.Name, in.Description, in.ActorId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.RoleAdminResult{Id: in.Id, Change: change}, nil
}
