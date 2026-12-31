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

// ResetUserPasswordLogic 重置 Web 密码并撤销目标账号的旧会话。
type ResetUserPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewResetUserPasswordLogic 绑定本次请求和身份服务依赖。
func NewResetUserPasswordLogic(ctx context.Context, s *svc.ServiceContext) *ResetUserPasswordLogic {
	return &ResetUserPasswordLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// ResetUserPassword 重置 Web 密码并撤销目标账号的旧会话。
func (l *ResetUserPasswordLogic) ResetUserPassword(in *pb.UserAdminResetRequest) (*pb.UserAdminWriteReply, error) {
	if in == nil || in.Client != "web" || !validUserPassword(in.NewPassword) {
		return nil, status.Error(codes.InvalidArgument, "重置参数无效")
	}
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "user.reset_password", in.Client); err != nil {
		return nil, err
	}
	hash, err := password.Hash(in.NewPassword)
	if err != nil {
		return nil, adminError(err)
	}
	// 在持有目标账号写锁时撤销旧会话，阻止并发登录以旧密码越过重置。
	err = adminWrite(l.ctx, l.svcCtx, in.ActorId, "user.reset_password", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantUser(l.ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
			return err
		}
		var id int64
		err := tx.QueryRowContext(l.ctx, `UPDATE identity.sys_user SET password_hash=$1,updated_by=$2,updated_at=now()
 WHERE client='web' AND id=$3 RETURNING id`, hash, in.ActorId, in.Id).Scan(&id)
		if err != nil {
			return err
		}
		return revokeUserSessions(l.ctx, l.svcCtx, id)
	})
	if err != nil {
		return nil, err
	}
	return &pb.UserAdminWriteReply{Id: in.Id, Change: &pb.AdminChange{ChangedFields: []string{"password"}, Summary: "密码已重置，会话已撤销"}}, nil
}
