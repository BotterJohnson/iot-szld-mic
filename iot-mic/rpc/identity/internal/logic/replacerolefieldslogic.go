package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReplaceRoleFieldsLogic 替换角色字段规则。
type ReplaceRoleFieldsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReplaceRoleFieldsLogic 绑定当前请求及身份服务依赖。
func NewReplaceRoleFieldsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRoleFieldsLogic {
	return &ReplaceRoleFieldsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ReplaceRoleFields 在授权上限内整体替换角色字段规则。
func (l *ReplaceRoleFieldsLogic) ReplaceRoleFields(in *pb.GrantAdminReplaceFieldsRequest) (*pb.GrantAdminFieldsReply, error) {
	if err := validateGrantFields(in); err != nil {
		return nil, err
	}
	var out *pb.GrantAdminFieldsReply
	// 同一事务内校验原有和替换后的角色，任何一步失败都撤销整次操作。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "field_scope.update", in.Client, func(tx *sql.Tx) error {

		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.RoleId); err != nil {
			return err
		}
		before, err := readGrantFields(l.ctx, tx, in.Client, in.RoleId)
		if err != nil {
			return err
		}
		if err := saveGrantFields(l.ctx, tx, in); err != nil {
			return err
		}
		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.RoleId); err != nil {
			return err
		}
		out, err = readGrantFields(l.ctx, tx, in.Client, in.RoleId)
		if err != nil {
			return err
		}
		out.Change = grantFieldsDelta(before, out)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
