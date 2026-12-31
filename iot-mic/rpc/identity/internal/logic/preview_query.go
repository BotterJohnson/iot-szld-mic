package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/preview"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// 在一条语句中读取当前身份、授权和设备判定。来源与字段按行合并，避免组数量乘以字段数量。
// login_log.source 沿用真实登录记录接口对同一角色查看权限的要求。
const previewSQL = `
WITH target AS MATERIALIZED (
    SELECT u.enabled, u.mobile_verified_at IS NOT NULL AS verified,
           EXISTS (SELECT 1 FROM identity.sys_permission p
                   WHERE p.client=$1 AND p.code=$3 AND p.enabled) AS active,
           CASE WHEN $4::bigint IS NULL THEN false ELSE
             identity.can_access_device($1::text,$2::bigint,$3::text,$4::bigint,$5::text[])
           END AS device_allowed
    FROM identity.sys_user u WHERE u.client=$1 AND u.id=$2
), roles AS (
    SELECT e.role_id,r.code,e.device_scope,
           EXISTS (SELECT 1 FROM identity.sys_role_permission rp
                   JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id)
                   WHERE rp.client=$1 AND rp.role_id=e.role_id AND p.enabled AND p.code=$3
                     AND ($3 <> 'login_log.source' OR EXISTS (
                         SELECT 1 FROM identity.sys_role_permission vp
                         JOIN identity.sys_permission v ON (v.client,v.id)=(vp.client,vp.permission_id)
                         WHERE vp.client=$1 AND vp.role_id=e.role_id AND v.enabled AND v.code='login_log.view'
                     ))) AS action_ok,
           (($4::bigint IS NULL AND $3 NOT IN ('device.create','device.import')) OR e.device_scope='all' OR
              (e.device_scope='selected' AND EXISTS (
                   SELECT 1 FROM identity.sys_role_device d
                   WHERE d.client=$1 AND d.role_id=e.role_id AND d.device_id=$4
              ))) AS scope_ok
    FROM identity.effective_role e
    JOIN identity.sys_role r ON (r.client,r.id)=(e.client,e.role_id)
    WHERE e.client=$1 AND e.user_id=$2
), details AS (
    SELECT ur.role_id,'direct' AS kind,NULL::bigint AS group_id,'' AS group_name,
           '' AS field_code,'' AS access_level
    FROM identity.sys_user_role ur WHERE ur.client=$1 AND ur.user_id=$2
    UNION ALL
    SELECT gr.role_id,'group',g.id,g.name,'',''
    FROM identity.sys_user_group ug
    JOIN identity.sys_group g ON (g.client,g.id)=(ug.client,ug.group_id) AND g.enabled
    JOIN identity.sys_group_role gr ON (gr.client,gr.group_id)=(g.client,g.id)
    WHERE ug.client=$1 AND ug.user_id=$2
    UNION ALL
    SELECT f.role_id,'field',NULL,'',f.field_code,f.access_level
    FROM identity.sys_role_field f JOIN roles r ON r.role_id=f.role_id
    WHERE f.client=$1 AND ($4::bigint IS NOT NULL OR $3 IN ('device.create','device.import'))
)
SELECT t.enabled,t.verified,t.active,t.device_allowed,
       r.role_id,coalesce(r.code,''),coalesce(r.device_scope,''),
       coalesce(r.action_ok,false),coalesce(r.scope_ok,false),
       coalesce(d.kind,''),d.group_id,coalesce(d.group_name,''),
       coalesce(d.field_code,''),coalesce(d.access_level,'')
FROM target t LEFT JOIN roles r ON true LEFT JOIN details d ON d.role_id=r.role_id
ORDER BY r.role_id,d.kind,d.group_id,d.field_code`

// previewPermission 按角色编号归并有序行，零值编号与未查到记录分别处理。
func previewPermission(ctx context.Context, q adminQuery, in *pb.PreviewPermissionRequest) (*pb.PreviewPermissionReply, error) {
	// protobuf 的空列表可能为 nil，V2 函数明确区分空数组和 NULL。
	fields := append([]string{}, in.WriteFields...)
	rows, err := q.QueryContext(ctx, previewSQL, in.Client, in.UserId, in.Action, in.DeviceId, fields)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var snapshot preview.Snapshot
	var current *pb.PreviewRole
	found := false
	for rows.Next() {
		var id, group sql.NullInt64
		var kind, name string
		var role pb.PreviewRole
		var field pb.PreviewField
		if err := rows.Scan(&snapshot.Enabled, &snapshot.MobileVerified, &snapshot.ActionEnabled, &snapshot.DeviceAllowed,
			&id, &role.RoleCode, &role.DeviceScope, &role.ActionMatched, &role.ScopeMatched,
			&kind, &group, &name, &field.Code, &field.AccessLevel); err != nil {
			return nil, err
		}
		found = true
		if !id.Valid {
			continue
		}
		if current == nil || current.RoleId != id.Int64 {
			role.RoleId = id.Int64
			current = &role
			snapshot.Roles = append(snapshot.Roles, current)
		}
		switch kind {
		case "direct":
			current.Sources = append(current.Sources, &pb.PreviewRoleSource{Kind: kind})
		case "group":
			current.Sources = append(current.Sources, &pb.PreviewRoleSource{Kind: kind, GroupId: &group.Int64, GroupName: &name})
		case "field":
			current.Fields = append(current.Fields, &field)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	return snapshot.Decide(in), nil
}
