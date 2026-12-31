package logic

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// CreatePermissionLogic 按资源和动作创建禁用权限。
type CreatePermissionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreatePermissionLogic 绑定本次请求及身份服务依赖。
func NewCreatePermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePermissionLogic {
	return &CreatePermissionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CreatePermission 创建动作。
func (l *CreatePermissionLogic) CreatePermission(in *pb.MenuAdminCreatePermissionRequest) (*pb.MenuAdminWriteReply, error) {
	if !permissionPart.MatchString(in.GetResource()) || !permissionPart.MatchString(in.GetAction()) ||
		len(in.Resource)+1+len(in.Action) > 128 || !validPermissionName(in.Name) {
		return nil, status.Error(codes.InvalidArgument, "动作编码或名称无效")
	}
	id := newID()
	// 只写入字典，角色授权另行管理。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "permission.create", in.Client, func(tx *sql.Tx) error {
		return insertPermission(l.ctx, tx, id, in)
	})
	if err != nil {
		return nil, err
	}
	return &pb.MenuAdminWriteReply{Id: id, Change: &pb.AdminChange{ChangedFields: []string{"resource", "action", "code", "name", "enabled"}, Summary: "新增禁用动作"}}, nil
}

var permissionPart = regexp.MustCompile("^[a-z][a-z0-9_]{0,63}$")

// validPermissionName 按数据库字符上限校验动作展示名称。
func validPermissionName(name string) bool {
	return name != "" && strings.TrimSpace(name) == name && utf8.RuneCountInString(name) <= 100 && !strings.ContainsAny(name, "\x00\r\n")
}

// insertPermission 在服务端生成唯一编码，初始状态固定禁用。
func insertPermission(ctx context.Context, tx *sql.Tx, id int64, in *pb.MenuAdminCreatePermissionRequest) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_permission(id,client,resource,action,code,name,enabled,created_by,updated_by)
 VALUES($1,$2,$3,$4,$5,$6,false,$7,$7)`, id, in.Client, in.Resource, in.Action, in.Resource+"."+in.Action, in.Name, in.ActorId)
	return err
}
