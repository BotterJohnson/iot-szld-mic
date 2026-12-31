package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateUserLogic 创建禁用且无角色的账号。
type CreateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreateUserLogic 绑定本次请求和身份服务依赖。
func NewCreateUserLogic(ctx context.Context, s *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// CreateUser 创建禁用且无角色的账号。
func (l *CreateUserLogic) CreateUser(in *pb.UserAdminCreateRequest) (*pb.UserAdminWriteReply, error) {
	if in == nil || !validUserFields(in.Client, in.Username, in.DisplayName, &in.Mobile, in.Profile) ||
		in.Password != "" && (in.Client != "web" || !validUserPassword(in.Password)) {
		return nil, status.Error(codes.InvalidArgument, "账号信息无效")
	}
	var hash string
	if in.Password != "" {
		// 计算摘要前先校验权限，事务内再核验，避免耗时计算占用管理写锁。
		if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "user.create", in.Client); err != nil {
			return nil, err
		}
		var err error
		hash, err = password.Hash(in.Password)
		if err != nil {
			return nil, adminError(err)
		}
	}
	id := newID()
	var change *pb.AdminChange
	// 只插入新账号，大小写重名或同端小程序手机号冲突交由唯一约束拒绝。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "user.create", in.Client, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(l.ctx, `INSERT INTO identity.sys_user
 (id,client,username,display_name,mobile,password_hash,enabled,created_by,updated_by)
 VALUES ($1,$2,NULLIF($3,''),$4,NULLIF($5,''),NULLIF($6,''),false,$7,$7)`,
			id, in.Client, in.Username, in.DisplayName, in.Mobile, hash, in.ActorId)
		if err != nil {
			return err
		}
		change = accountChanges(nil, in.Username, in.DisplayName, &in.Mobile, in.Profile)
		if hash != "" {
			change.ChangedFields = append(change.ChangedFields, "password")
		}
		return saveUserProfile(l.ctx, tx, in.ActorId, in.Client, id, in.Profile)
	})
	if err != nil {
		return nil, err
	}
	return &pb.UserAdminWriteReply{Id: id, Change: change}, nil
}
