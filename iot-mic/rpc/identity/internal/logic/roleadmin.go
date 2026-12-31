package logic

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// validRoleText 按 V2 的字符上限检查角色基础字段，说明允许换行。
func validRoleText(code, name, description string) bool {
	for _, text := range []string{code, name} {
		if text == "" || strings.TrimSpace(text) != text || strings.ContainsAny(text, "\x00\r\n") || !utf8.ValidString(text) {
			return false
		}
	}
	return utf8.RuneCountInString(code) <= 64 && utf8.RuneCountInString(name) <= 100 && utf8.ValidString(description) && !strings.ContainsRune(description, 0)
}

// validateRoleSet 省略角色集合不能等同于显式清空，重复编号也不自动合并。
func validateRoleSet(set *pb.RoleAdminRoleSet) error {
	if set == nil || len(set.RoleIds) > 100 {
		return status.Error(codes.InvalidArgument, "请明确提交最多一百个角色")
	}
	seen := make(map[int64]bool, len(set.RoleIds))
	for _, id := range set.RoleIds {
		if seen[id] {
			return status.Error(codes.InvalidArgument, "角色重复")
		}
		seen[id] = true
	}
	return nil
}

// roleBindings 在同一快照中查询所有来源，保留已停用的角色和组供管理者解除绑定。
func roleBindings(ctx context.Context, q adminQuery, client string, id int64, group bool) (*pb.RoleAdminBindings, error) {
	target := `SELECT 1 FROM identity.sys_user WHERE client=$1 AND id=$2`
	sources := `SELECT role_id,NULL::bigint AS group_id,NULL::text AS group_name,NULL::boolean AS enabled
        FROM identity.sys_user_role WHERE client=$1 AND user_id=$2
        UNION ALL
        SELECT gr.role_id,g.id,g.name,g.enabled FROM identity.sys_user_group ug
        JOIN identity.sys_group g ON (g.client,g.id)=(ug.client,ug.group_id)
        JOIN identity.sys_group_role gr ON (gr.client,gr.group_id)=(g.client,g.id)
        WHERE ug.client=$1 AND ug.user_id=$2`
	if group {
		target = `SELECT 1 FROM identity.sys_group WHERE client=$1 AND id=$2`
		sources = `SELECT role_id,NULL::bigint AS group_id,NULL::text AS group_name,NULL::boolean AS enabled
            FROM identity.sys_group_role WHERE client=$1 AND group_id=$2`
	}
	// 只拼接本地固定查询片段。左连接保证目标存在但无角色时仍然返回一行。
	rows, err := q.QueryContext(ctx, `WITH target AS (`+target+`), sources AS (`+sources+`)
        SELECT r.id,r.code,r.name,r.description,r.enabled,r.device_scope,s.group_id,s.group_name,s.enabled
        FROM target LEFT JOIN sources s ON true LEFT JOIN identity.sys_role r ON r.client=$1 AND r.id=s.role_id
        ORDER BY r.id,s.group_id`, client, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.RoleAdminBindings{}
	found := false
	var binding *pb.RoleAdminBinding
	for rows.Next() {
		found = true
		var roleID, groupID *int64
		var code, name, description, scope, groupName *string
		var enabled, groupEnabled *bool
		if err := rows.Scan(&roleID, &code, &name, &description, &enabled, &scope, &groupID, &groupName, &groupEnabled); err != nil {
			return nil, err
		}
		if roleID == nil {
			continue
		}
		if binding == nil || binding.Role.Id != *roleID {
			binding = &pb.RoleAdminBinding{Role: &pb.RoleAdminItem{Id: *roleID, Client: client, Code: *code, Name: *name, Description: description, Enabled: *enabled, DeviceScope: *scope}}
			out.Items = append(out.Items, binding)
		}
		if groupID == nil {
			binding.Direct = true
			continue
		}
		binding.Groups = append(binding.Groups, &pb.RoleAdminSource{GroupId: *groupID, GroupName: *groupName, Enabled: *groupEnabled})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	return out, nil
}

// roleGroupMembers 在管理写锁内列出本组全部直属成员，停用组或账号也不能借重新启用绕过授权上限。
func roleGroupMembers(ctx context.Context, tx *sql.Tx, client string, groupID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT user_id FROM identity.sys_user_group WHERE client=$1 AND group_id=$2 ORDER BY user_id`, client, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// replaceRoleBindings 在共享管理写锁下先校验原有和待授角色，再按差集更新单一来源，保留未动关系的创建信息。
func replaceRoleBindings(ctx context.Context, tx *sql.Tx, in *pb.RoleAdminReplaceRequest, group bool, change *pb.AdminChange) error {
	check := checkGrantUser
	remove := `DELETE FROM identity.sys_user_role WHERE client=$1 AND user_id=$2 AND role_id=$3`
	add := `INSERT INTO identity.sys_user_role(id,client,user_id,role_id,created_by) VALUES ($1,$2,$3,$4,$5)`
	if group {
		check = checkGrantGroup
		remove = `DELETE FROM identity.sys_group_role WHERE client=$1 AND group_id=$2 AND role_id=$3`
		add = `INSERT INTO identity.sys_group_role(id,client,group_id,role_id,created_by) VALUES ($1,$2,$3,$4,$5)`
	}
	if err := check(ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
		return err
	}
	current, err := roleBindings(ctx, tx, in.Client, in.Id, group)
	if err != nil {
		return err
	}
	var before []int64
	for _, item := range current.Items {
		if item.Direct {
			before = append(before, item.Role.Id)
		}
	}
	added, removed := adminDelta(before, in.Roles.RoleIds)
	var members []int64
	if group && len(added)+len(removed) > 0 {
		// 成员可能经其他组或直授持有更高权限。删除关系前先查，避免撤权掩盖原有权限。
		members, err = roleGroupMembers(ctx, tx, in.Client, in.Id)
		if err != nil {
			return err
		}
		if err := checkGrantUsers(ctx, tx, in.ActorId, in.Client, members); err != nil {
			return err
		}
	}
	for _, id := range added {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity.sys_role WHERE client=$1 AND id=$2)`, in.Client, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return status.Error(codes.InvalidArgument, "所选角色不存在或入口错误")
		}
		if err := checkGrantRole(ctx, tx, in.ActorId, in.Client, id); err != nil {
			return err
		}
	}
	for _, id := range removed {
		if _, err := tx.ExecContext(ctx, remove, in.Client, in.Id, id); err != nil {
			return err
		}
	}
	for _, id := range added {
		if _, err := tx.ExecContext(ctx, add, newID(), in.Client, in.Id, id, in.ActorId); err != nil {
			return err
		}
	}
	if group && len(members) > 0 {
		// 写后按同一批成员复查合并后的权限，拒绝时外层管理事务回滚全部关系。
		if err := checkGrantUsers(ctx, tx, in.ActorId, in.Client, members); err != nil {
			return err
		}
	}
	change.AddedIds, change.RemovedIds = added, removed
	if len(added)+len(removed) > 0 {
		change.ChangedFields = []string{"roleIds"}
	}
	change.Summary = fmt.Sprintf("直接角色从%d项改为%d项，新增%d项，移除%d项", len(before), len(in.Roles.RoleIds), len(added), len(removed))
	return nil
}
