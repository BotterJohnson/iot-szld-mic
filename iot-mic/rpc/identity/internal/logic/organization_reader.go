package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// organizationReader 只提供展示用的组织关系，不参与角色授予和权限判定。
type organizationReader interface {
	// Groups 按入口返回带父级和直属人数的节点，不预设层数。
	Groups(ctx context.Context, client string) ([]*pb.GroupAdminItem, error)
	// DirectMembers 只返回本组账号编号，空组和组不存在须可区分。
	DirectMembers(ctx context.Context, client string, id int64) ([]int64, error)
}

// organizationRead 将本地权限查询与可替换的组织读取器分开。
type organizationRead struct {
	ctx         context.Context
	permissions adminQuery
	reader      organizationReader
}

// newOrganizationRead 为两个组织查询入口统一装配本地读取器。
func newOrganizationRead(ctx context.Context, s *svc.ServiceContext) organizationRead {
	if s == nil || s.DB == nil {
		return organizationRead{ctx: ctx}
	}
	return organizationRead{ctx: ctx, permissions: s.DB, reader: localOrganizationReader{db: s.DB}}
}

// authorize 每次查询前都用本地账号权限复核读取动作及小程序入口权限。
func (r organizationRead) authorize(actorID int64, client string) error {
	if r.permissions == nil {
		return adminError(sql.ErrConnDone)
	}
	return requireAdminAction(r.ctx, r.permissions, actorID, "group.read", client)
}

// localOrganizationReader 从本地用户组和直属成员关系读取组织数据。
type localOrganizationReader struct {
	db adminQuery
}

// Groups 保留原有父级排序，只统计直接挂在该节点下的账号。
func (r localOrganizationReader) Groups(ctx context.Context, client string) ([]*pb.GroupAdminItem, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT g.id,g.client,g.parent_id,g.code,g.name,g.enabled,count(m.user_id)
 FROM identity.sys_group g LEFT JOIN identity.sys_user_group m ON m.client=g.client AND m.group_id=g.id
 WHERE g.client=$1 GROUP BY g.id ORDER BY g.parent_id NULLS FIRST,g.id`, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*pb.GroupAdminItem
	for rows.Next() {
		g := new(pb.GroupAdminItem)
		if err = rows.Scan(&g.Id, &g.Client, &g.ParentId, &g.Code, &g.Name, &g.Enabled, &g.MemberCount); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// DirectMembers 读取本组直属账号，不递归收集下级组成员。
func (r localOrganizationReader) DirectMembers(ctx context.Context, client string, groupID int64) ([]int64, error) {
	// 左连接区分组不存在和组内无人，零号用户仍是有效成员。
	rows, err := r.db.QueryContext(ctx, `SELECT m.user_id FROM identity.sys_group g
 LEFT JOIN identity.sys_user_group m ON m.client=g.client AND m.group_id=g.id
 WHERE g.client=$1 AND g.id=$2 ORDER BY m.user_id`, client, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	found := false
	for rows.Next() {
		found = true
		var id sql.NullInt64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		if id.Valid {
			out = append(out, id.Int64)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	return out, nil
}
