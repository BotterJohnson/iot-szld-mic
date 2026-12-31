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

// UpdateUserLogic 按账号所属入口更新基本信息和管理资料。
type UpdateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewUpdateUserLogic 绑定本次请求和身份服务依赖。
func NewUpdateUserLogic(ctx context.Context, s *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// UpdateUser 按账号所属入口更新基本信息和管理资料。
func (l *UpdateUserLogic) UpdateUser(in *pb.UserAdminUpdateRequest) (*pb.UserAdminWriteReply, error) {
	if in == nil || !validUserFields(in.Client, in.Username, in.DisplayName, in.Mobile, in.Profile) {
		return nil, status.Error(codes.InvalidArgument, "账号信息无效")
	}
	var change *pb.AdminChange
	// 修改手机号和清除验证时间必须在同一条语句内完成，省略手机号不影响原验证。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "user.update", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantUser(l.ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
			return err
		}
		var err error
		change, err = editAdminUser(l.ctx, tx, in)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.UserAdminWriteReply{Id: in.Id, Change: change}, nil
}

// editAdminUser 使用原账号计算实际差异，资料与手机号验证状态随主记录一起提交。
func editAdminUser(ctx context.Context, tx *sql.Tx, in *pb.UserAdminUpdateRequest) (*pb.AdminChange, error) {
	old, err := readAdminUser(ctx, tx, in.Client, in.Id)
	if err != nil {
		return nil, err
	}
	change := accountChanges(old, in.Username, in.DisplayName, in.Mobile, in.Profile)
	var id int64
	err = tx.QueryRowContext(ctx, `UPDATE identity.sys_user SET
 username=NULLIF($3,''),display_name=$4,
 mobile_verified_at=CASE WHEN $5::text IS NULL OR mobile IS NOT DISTINCT FROM NULLIF($5,'')
 THEN mobile_verified_at ELSE NULL END,
 mobile=CASE WHEN $5::text IS NULL THEN mobile ELSE NULLIF($5,'') END,
 updated_by=$6,updated_at=now() WHERE client=$1 AND id=$2 RETURNING id`,
		in.Client, in.Id, in.Username, in.DisplayName, in.Mobile, in.ActorId).Scan(&id)
	if err != nil {
		return nil, err
	}
	return change, saveUserProfile(ctx, tx, in.ActorId, in.Client, id, in.Profile)
}
