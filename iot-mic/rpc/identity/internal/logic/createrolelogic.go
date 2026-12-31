package logic

import (
	"context"
	"database/sql"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// CreateRoleLogic 创建角色，设备范围默认为 none。
type CreateRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreateRoleLogic 绑定当前请求上下文与身份服务依赖。
func NewCreateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRoleLogic {
	return &CreateRoleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建角色，设备范围默认为 none。
func (l *CreateRoleLogic) CreateRole(in *pb.RoleAdminCreateRequest) (*pb.RoleAdminResult, error) {
	if in.Enabled == nil || !validRoleText(in.Code, in.Name, in.GetDescription()) {
		return nil, status.Error(codes.InvalidArgument, "无效角色信息")
	}
	id := newID()
	change := &pb.AdminChange{ChangedFields: []string{"client", "code", "name", "enabled"}, Summary: "创建停用角色"}
	if in.GetEnabled() {
		change.Summary = "创建启用角色"
	}
	if in.GetDescription() != "" {
		change.ChangedFields = append(change.ChangedFields, "description")
	}
	// 新建角色不授予权限，设备范围使用数据库默认值 none。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "role.create", in.Client, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(l.ctx, `INSERT INTO identity.sys_role(id,client,code,name,description,enabled,created_by,updated_by)
        VALUES ($1,$2,$3,$4,NULLIF($5,''),$6,$7,$7)`, id, in.Client, in.Code, in.Name, in.Description, in.GetEnabled(), in.ActorId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.RoleAdminResult{Id: id, Change: change}, nil
}
