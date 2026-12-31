package useradmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

// CreateUserLogic 创建禁用且无角色的账号。
type CreateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreateUserLogic 绑定当前请求和身份服务客户端。
func NewCreateUserLogic(ctx context.Context, s *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// CreateUser 创建禁用且无角色的账号，只传递契约中声明的业务字段。
func (l *CreateUserLogic) CreateUser(actorID int64, req *types.UserAdminCreateRequest) (types.UserAdminWriteData, error) {
	var out types.UserAdminWriteData
	// 只有设置 Web 密码时身份服务才会计算摘要，无密码建号沿用默认时限。
	var opts []grpc.CallOption
	if req.Client == "web" && req.Password != "" {
		opts = append(opts, svc.PasswordCallTimeout())
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.CreateUser(l.ctx, &identity.UserAdminCreateRequest{
		ActorId: actorID, Client: req.Client, Username: req.Username, DisplayName: req.DisplayName,
		Mobile: req.Mobile, Password: req.Password, Profile: profileInput(req.Profile),
	}, opts...)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
