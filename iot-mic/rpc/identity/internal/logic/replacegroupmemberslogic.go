// Code scaffolded by goctl. Safe to edit.

package logic

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReplaceGroupMembersLogic 全量替换用户组成员。
type ReplaceGroupMembersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReplaceGroupMembersLogic 绑定请求上下文和服务依赖。
func NewReplaceGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceGroupMembersLogic {
	return &ReplaceGroupMembersLogic{ctx: ctx, svcCtx: svcCtx}
}

// ReplaceGroupMembers 全量替换用户组成员。
func (l *ReplaceGroupMembersLogic) ReplaceGroupMembers(in *pb.GroupAdminReplaceGroupMembersRequest) (*pb.GroupAdminResult, error) {

	if in.GetMembers() == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少成员集合")
	}
	id := in.Id
	change := &pb.AdminChange{Summary: "全量替换用户组成员"}
	// 权限校验和组变更在同一管理事务内完成。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "group.members", in.Client, func(tx *sql.Tx) error {
		// 先确认组存在，防止清空不存在的组也返回成功。
		if err := tx.QueryRowContext(l.ctx, `SELECT id FROM identity.sys_group WHERE client=$1 AND id=$2 FOR UPDATE`, in.Client, id).Scan(&id); err != nil {
			return err
		}
		if err := checkGrantGroup(l.ctx, tx, in.ActorId, in.Client, id); err != nil {
			return err
		}
		// 在同一事务内比较原成员和目标集合，仅记录增删编号。
		rows, err := tx.QueryContext(l.ctx, `SELECT user_id FROM identity.sys_user_group WHERE client=$1 AND group_id=$2`, in.Client, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		var before []int64
		for rows.Next() {
			var member int64
			if err = rows.Scan(&member); err != nil {
				return err
			}
			before = append(before, member)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		change.AddedIds, change.RemovedIds = adminDelta(before, in.Members.UserIds)
		if len(change.AddedIds)+len(change.RemovedIds) == 0 {
			return nil
		}
		change.ChangedFields = []string{"userIds"}
		change.Summary = fmt.Sprintf("组成员新增%d人，移除%d人", len(change.AddedIds), len(change.RemovedIds))
		affected := append(append([]int64{}, change.AddedIds...), change.RemovedIds...)
		return replaceCheckedGroupUsers(l.ctx, tx, in.Client, id, in.ActorId, in.Members.UserIds, affected)
	})
	if err != nil {
		return nil, err
	}
	return &pb.GroupAdminResult{Id: id, Change: change}, nil
}

// replaceCheckedGroupUsers 在同一管理写事务内核对增删成员的原授权和变更后授权，越权时由外层回滚。
func replaceCheckedGroupUsers(ctx context.Context, tx *sql.Tx, client string, groupID, actorID int64, users, affected []int64) error {
	if err := checkGrantUsers(ctx, tx, actorID, client, affected); err != nil {
		return err
	}
	if err := replaceGroupUsers(ctx, tx, client, groupID, actorID, users); err != nil {
		return err
	}
	return checkGrantUsers(ctx, tx, actorID, client, affected)
}
