package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetUserLogic 按入口与账号编号读取详情，不读取密码摘要。
type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetUserLogic 绑定本次请求和身份服务依赖。
func NewGetUserLogic(ctx context.Context, s *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// GetUser 按入口与账号编号读取详情，不读取密码摘要。
func (l *GetUserLogic) GetUser(in *pb.UserAdminGetRequest) (*pb.UserAdminDetailReply, error) {
	if in == nil || in.Client != "web" && in.Client != "mini" {
		return nil, status.Error(codes.InvalidArgument, "账号入口无效")
	}
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "user.read", in.Client); err != nil {
		return nil, err
	}
	return readAdminUser(l.ctx, l.svcCtx.DB, in.Client, in.Id)
}

// readAdminUser 在详情和编辑事务中按相同条件读取账号及资料。
func readAdminUser(ctx context.Context, q adminQuery, client string, id int64) (*pb.UserAdminDetailReply, error) {
	u, p := &pb.UserAdminItem{}, &pb.UserAdminProfile{}
	var hasProfile bool
	err := q.QueryRowContext(ctx, `SELECT
 u.id,u.client,COALESCE(u.username,''),u.display_name,COALESCE(u.mobile,''),u.enabled,u.mobile_verified_at IS NOT NULL,
 p.id IS NOT NULL,COALESCE(p.real_name,''),COALESCE(p.avatar_key,''),COALESCE(p.email,''),
 COALESCE(p.employee_no,''),COALESCE(p.department_name,''),COALESCE(p.job_title,''),COALESCE(p.remark,'')
 FROM identity.sys_user u LEFT JOIN identity.sys_user_profile p ON (p.client,p.user_id)=(u.client,u.id)
 WHERE u.client=$1 AND u.id=$2`, client, id).Scan(
		&u.Id, &u.Client, &u.Username, &u.DisplayName, &u.Mobile, &u.Enabled, &u.MobileVerified,
		&hasProfile, &p.RealName, &p.AvatarKey, &p.Email, &p.EmployeeNo, &p.DepartmentName, &p.JobTitle, &p.Remark)
	if err != nil {
		return nil, adminError(err)
	}
	if !hasProfile {
		p = nil
	}
	return &pb.UserAdminDetailReply{User: u, Profile: p}, nil
}
