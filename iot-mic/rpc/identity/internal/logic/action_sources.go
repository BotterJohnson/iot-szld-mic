package logic

import (
	"context"
	"database/sql"
	"maps"
	"slices"
)

// actionSources 只收集本次动作命中的启用角色和实际来源组，直接与组授权同时存在时角色只记一次。
// 多个角色来自同一组时组 ID 去重，绝不从聚合后的权限快照反推来源。
func actionSources(ctx context.Context, q adminQuery, actorID int64, action string) ([]int64, []int64, error) {
	rows, err := q.QueryContext(ctx, `WITH matched AS (
        SELECT e.client,e.user_id,e.role_id FROM identity.effective_role e
        JOIN identity.sys_role_permission rp ON (rp.client,rp.role_id)=(e.client,e.role_id)
        JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id)
        WHERE e.client='web' AND e.user_id=$1 AND p.enabled AND p.code=$2
    ), sources AS (
        SELECT ug.client,ug.user_id,gr.role_id,g.id FROM identity.sys_user_group ug
        JOIN identity.sys_group g ON (g.client,g.id)=(ug.client,ug.group_id)
        JOIN identity.sys_group_role gr ON (gr.client,gr.group_id)=(g.client,g.id)
        WHERE ug.client='web' AND ug.user_id=$1 AND g.enabled
    )
    SELECT m.role_id,s.id FROM matched m LEFT JOIN sources s USING(client,user_id,role_id)`, actorID, action)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	roles, groups := map[int64]bool{}, map[int64]bool{}
	for rows.Next() {
		var roleID int64
		var groupID sql.NullInt64
		if err := rows.Scan(&roleID, &groupID); err != nil {
			return nil, nil, err
		}
		roles[roleID] = true
		if groupID.Valid {
			groups[groupID.Int64] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return slices.Sorted(maps.Keys(roles)), slices.Sorted(maps.Keys(groups)), nil
}
