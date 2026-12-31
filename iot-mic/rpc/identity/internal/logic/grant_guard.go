package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// roleAuthority 按角色保留权限、设备和字段的对应关系，不把多个角色的范围合并。
type roleAuthority struct {
	scope       string
	permissions map[string]bool
	devices     map[int64]bool
	fields      map[string]string
}

// grantSet 按角色 ID 去重，同一角色从不同用户组授予时仍只计算一次。
type grantSet map[int64]*roleAuthority

// has 管理动作只要求操作者通过任一有效角色取得该动作。
func (a grantSet) has(action string) bool {
	for _, role := range a {
		if role.permissions[action] {
			return true
		}
	}
	return false
}

// full 根据完整动作清单识别管理员，读取操作者角色时已确认账号启用且有密码。
func (a grantSet) full() bool {
	for _, action := range adminpolicy.Actions() {
		if !a.has(action) {
			return false
		}
	}
	return true
}

// contains 判断一个来源角色能否独立覆盖目标角色的全部授权。
func (a *roleAuthority) contains(target *roleAuthority) bool {
	for p := range target.permissions {
		if !a.permissions[p] {
			return false
		}
	}
	if target.scope != "none" && a.scope != "all" {
		if a.scope != "selected" || target.scope != "selected" {
			return false
		}
		for id := range target.devices {
			if !a.devices[id] {
				return false
			}
		}
	}
	for field, access := range target.fields {
		if own := a.fields[field]; own != "write" && own != access {
			return false
		}
	}
	return true
}

// within 判断操作后每个有效角色是否仍在操作前的单一来源权限内。
func (a grantSet) within(targets grantSet) bool {
	for _, target := range targets {
		found := false
		for _, own := range a {
			if own.contains(target) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// covers 普通管理员也必须另外具备授予全部设备的动作，已有全部设备使用范围不等于能转授。
func (a grantSet) covers(targets grantSet) bool {
	if a.full() {
		return true
	}
	for _, target := range targets {
		if target.scope == "all" && !a.has("device_scope.all") {
			return false
		}
	}
	return a.within(targets)
}

// 按固定关联查找受影响角色。目标侧保留停用角色、组和动作，防止先改授权再启用。
const (
	ownRoles = `SELECT e.role_id FROM identity.effective_role e JOIN identity.sys_user u
        ON (u.client,u.id)=(e.client,e.user_id) WHERE e.client=$1 AND e.user_id=$2 AND coalesce(u.password_hash,'')<>''`
	userRoles = `SELECT role_id FROM identity.sys_user_role WHERE client=$1 AND user_id=ANY($2::bigint[])
        UNION SELECT gr.role_id FROM identity.sys_user_group ug JOIN identity.sys_group_role gr
        ON (gr.client,gr.group_id)=(ug.client,ug.group_id) WHERE ug.client=$1 AND ug.user_id=ANY($2::bigint[])`
	groupRoles      = `SELECT role_id FROM identity.sys_group_role WHERE client=$1 AND group_id=$2`
	singleRole      = `SELECT id FROM identity.sys_role WHERE client=$1 AND id=$2`
	permissionRoles = `SELECT role_id FROM identity.sys_role_permission WHERE client=$1 AND permission_id=$2`
	menuRoles       = `SELECT role_id FROM identity.sys_role_menu WHERE client=$1 AND menu_id=$2`
)

// readGrants selector 只能取上方固定查询，业务值均通过参数绑定；单次查询避免角色、设备和字段笛卡尔积。
func readGrants[T int64 | []int64](ctx context.Context, q adminQuery, client string, id T, selector string) (grantSet, error) {
	rows, err := q.QueryContext(ctx, `WITH target AS (
        SELECT id,device_scope,client FROM identity.sys_role WHERE client=$1 AND id IN (`+selector+`)
    )
    SELECT id,device_scope,'role','','',0::bigint FROM target
    UNION ALL
    SELECT t.id,t.device_scope,'action',p.code,'',0 FROM target t
      JOIN identity.sys_role_permission rp ON (rp.client,rp.role_id)=(t.client,t.id)
      JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id)
      WHERE p.enabled OR NOT $3::boolean
    UNION ALL
    SELECT t.id,t.device_scope,'device','','',d.device_id FROM target t
      JOIN identity.sys_role_device d ON (d.client,d.role_id)=(t.client,t.id) WHERE t.device_scope='selected'
    UNION ALL
    SELECT t.id,t.device_scope,'field',f.field_code,f.access_level,0 FROM target t
      JOIN identity.sys_role_field f ON (f.client,f.role_id)=(t.client,t.id)`, client, id, selector == ownRoles)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := grantSet{}
	for rows.Next() {
		var roleID, deviceID int64
		var scope, kind, code, access string
		if err := rows.Scan(&roleID, &scope, &kind, &code, &access, &deviceID); err != nil {
			return nil, err
		}
		role := result[roleID]
		if role == nil {
			role = &roleAuthority{scope: scope, permissions: map[string]bool{}, devices: map[int64]bool{}, fields: map[string]string{}}
			result[roleID] = role
		}
		switch kind {
		case "action":
			role.permissions[code] = true
		case "device":
			role.devices[deviceID] = true
		case "field":
			// 同一角色若同时保留旧字段名和新字段名，写入授权包含读取。
			name := grantfields.Canonical(code)
			if role.fields[name] != "write" {
				role.fields[name] = access
			}
		}
	}
	return result, rows.Err()
}

// actorGrants 操作主体始终是 Web 用户，不能由被管理入口切换。
func actorGrants(ctx context.Context, q adminQuery, id int64) (grantSet, error) {
	return readGrants(ctx, q, "web", id, ownRoles)
}

// checkGrantTarget 校验所有被编辑或被转授的角色，空目标不附带任何权限。
func checkGrantTarget[T int64 | []int64](ctx context.Context, tx *sql.Tx, actorID int64, client string, id T, selector string) error {
	if client != "web" && client != "mini" {
		return status.Error(codes.InvalidArgument, "入口无效")
	}
	actor, err := actorGrants(ctx, tx, actorID)
	if err != nil {
		return adminError(err)
	}
	if actor.full() {
		return nil
	}
	target, err := readGrants(ctx, tx, client, id, selector)
	if err != nil {
		return adminError(err)
	}
	if len(actor) == 0 || !actor.covers(target) {
		return status.Error(codes.PermissionDenied, "超出可授予范围")
	}
	return nil
}

// checkGrantRole 角色授权前后都必须验证授予上限。
func checkGrantRole(ctx context.Context, tx *sql.Tx, actorID int64, client string, id int64) error {
	return checkGrantTarget(ctx, tx, actorID, client, id, singleRole)
}

// checkGrantUser 修改账号及其凭据前检查直接角色与全部组角色。
func checkGrantUser(ctx context.Context, tx *sql.Tx, actorID int64, client string, id int64) error {
	return checkGrantUsers(ctx, tx, actorID, client, []int64{id})
}

// checkGrantUsers 批量核验组成员的所有直接和间接角色，避免逐个成员查询管理员授权。
func checkGrantUsers(ctx context.Context, tx *sql.Tx, actorID int64, client string, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return checkGrantTarget(ctx, tx, actorID, client, ids, userRoles)
}

// checkGrantGroup 改变成员和组属性前验证组已有权限。
func checkGrantGroup(ctx context.Context, tx *sql.Tx, actorID int64, client string, id int64) error {
	return checkGrantTarget(ctx, tx, actorID, client, id, groupRoles)
}

// checkGrantPermission 改变动作状态前检查所有关联角色。
func checkGrantPermission(ctx context.Context, tx *sql.Tx, actorID int64, client string, id int64) error {
	return checkGrantTarget(ctx, tx, actorID, client, id, permissionRoles)
}

// checkGrantMenu 修改页面配置前检查关联角色。
func checkGrantMenu(ctx context.Context, tx *sql.Tx, actorID int64, client string, id int64) error {
	return checkGrantTarget(ctx, tx, actorID, client, id, menuRoles)
}
