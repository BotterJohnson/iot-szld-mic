package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
)

// page 定义页面入口与同一角色必须具备的动作，前两项只复用 M2 已有页面。
type page struct{ code, title, route, action string }

var pages = []page{
	{"account", "个人主页", "/account", "account.view"},
	{"login-records", "登录记录", "/account/login-records", "login_log.view"},
	{"m3_users", "用户管理", "/identity/users", "user.read"},
	{"m3_groups", "用户组", "/identity/groups", "group.read"},
	{"m3_roles", "角色管理", "/identity/roles", "role.read"},
	{"m3_menus", "菜单管理", "/identity/menus", "menu.read"},
	{"m3_permissions", "权限管理", "/identity/permissions", "permission.read"},
	{"m3_mini_users", "小程序用户", "/identity/mini-users", "mini.manage"},
}

// labels 只定义展示名，管理权限集合由 adminpolicy 统一决定。
var labels = map[string]string{
	"account.view": "查看个人主页", "login_log.view": "查看登录记录",
	"user.read": "查看用户", "user.create": "创建用户", "user.update": "编辑用户", "user.status": "启停用户", "user.approve": "审批注册", "user.reset_password": "重置密码",
	"group.read": "查看用户组", "group.create": "创建用户组", "group.update": "编辑用户组", "group.status": "启停用户组", "group.members": "管理组成员",
	"role.read": "查看角色", "role.create": "创建角色", "role.update": "编辑角色", "role.status": "启停角色", "role.delete": "删除角色", "role.assign": "分配角色",
	"permission.read": "查看权限", "permission.create": "创建权限", "permission.update": "编辑权限", "permission.status": "启停权限", "permission.grant": "授予动作", "permission.preview": "预览权限",
	"menu.read": "查看菜单", "menu.create": "创建菜单", "menu.update": "编辑菜单", "menu.status": "启停菜单", "menu.grant": "授权菜单",
	"device_scope.read": "查看设备范围", "device_scope.update": "编辑设备范围", "device_scope.all": "授予全部设备范围",
	"field_scope.read": "查看字段权限", "field_scope.update": "编辑字段权限", "mini.manage": "管理小程序授权", "mini.operations": "查询小程序操作",
	"device.read": "查看设备", "device.update": "编辑设备", "firmware.upgrade": "升级固件",
}

var errMismatch = errors.New("本地账号或授权定义不匹配")

// Initialize 和管理写操作串行。无凭据只准新增，有凭据只校验，不自动修复撤权或接管旧账号。
func Initialize(ctx context.Context, tx *sql.Tx, prior *credential) (credential, error) {
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(72911, 1)"); err != nil {
		return credential{}, errMismatch
	}
	fresh := prior == nil
	var c credential
	var role int64
	if fresh {
		c = credential{idgen.InitAccess(), accountName, rand.Text()}
		role = idgen.InitAccess()
		hash, err := password.Hash(c.Password)
		if err != nil {
			return credential{}, errMismatch
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user(id,client,username,display_name,password_hash,enabled,created_by)
   VALUES($1,'web',$2,'权限联调管理员',$3,true,$1)`, c.UserID, accountName, hash); err != nil {
			return credential{}, errMismatch
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,device_scope,enabled,created_by)
   VALUES($1,'web',$2,'权限联调管理员','none',true,$3)`, role, accountName, c.UserID); err != nil {
			return credential{}, errMismatch
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user_role(id,client,user_id,role_id,created_by)
   VALUES($1,'web',$2,$3,$2)`, idgen.InitAccess(), c.UserID, role); err != nil {
			return credential{}, errMismatch
		}
	} else {
		c = *prior
		var hash string
		err := tx.QueryRowContext(ctx, `SELECT r.id,u.password_hash FROM identity.sys_user u
    JOIN identity.sys_user_role ur ON (ur.client,ur.user_id)=(u.client,u.id)
    JOIN identity.sys_role r ON (r.client,r.id)=(ur.client,ur.role_id)
    WHERE u.client='web' AND u.id=$1 AND u.username=$2 AND u.enabled AND r.enabled
      AND r.code=$2 AND r.device_scope='none' AND u.created_by=u.id AND ur.created_by=u.id AND r.created_by=u.id`, c.UserID, accountName).Scan(&role, &hash)
		if err != nil || c.Username != accountName || !password.Verify(hash, c.Password) {
			return credential{}, errMismatch
		}
	}
	if err := initializeGrants(ctx, tx, c.UserID, role, fresh); err != nil {
		return credential{}, errMismatch
	}
	if err := initializePages(ctx, tx, c.UserID, role, fresh); err != nil {
		return credential{}, errMismatch
	}
	return c, nil
}

// initializeGrants 只向管理角色分配管理动作和本人记录权限。设备操作仅供后续显式选择。
func initializeGrants(ctx context.Context, tx *sql.Tx, owner, role int64, fresh bool) error {
	grants := append(adminpolicy.Actions(), "login_log.view")
	for _, client := range []string{"web", "mini"} {
		codes := []string{"device.read", "device.update", "firmware.upgrade"}
		if client == "web" {
			codes = append(codes, grants...)
		}
		for _, code := range codes {
			resource, action, ok := strings.Cut(code, ".")
			if !ok || labels[code] == "" {
				return errMismatch
			}
			shared := code == "account.view" || code == "login_log.view"
			if fresh && !shared {
				if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_permission(id,client,code,resource,action,name,enabled,created_by)
     VALUES($1,$2,$3,$4,$5,$6,true,$7)`, idgen.InitAccess(), client, code, resource, action, labels[code], owner); err != nil {
					return err
				}
			}
			var id int64
			err := tx.QueryRowContext(ctx, `SELECT id FROM identity.sys_permission WHERE client=$1 AND code=$2 AND resource=$3 AND action=$4 AND name=$5
    AND enabled AND ($6 OR created_by=$7) FOR SHARE`, client, code, resource, action, labels[code], shared, owner).Scan(&id)
			if err != nil {
				return err
			}
			if fresh && client == "web" && slices.Contains(grants, code) {
				if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id,created_by)
      VALUES($1,'web',$2,$3,$4)`, idgen.InitAccess(), role, id, owner); err != nil {
					return err
				}
			}
		}
	}
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT count(*)=$3 AND bool_and(rp.created_by IS NOT DISTINCT FROM $2 AND p.code=ANY($4::text[]))
 FROM identity.sys_role_permission rp JOIN identity.sys_permission p ON (rp.client,rp.permission_id)=(p.client,p.id)
 WHERE rp.client='web' AND rp.role_id=$1`, role, owner, len(grants), grants).Scan(&valid)
	if err != nil || !valid {
		return errMismatch
	}
	return nil
}

// initializePages 两个基础页面只做严格匹配。新增目录与六个子页面各自独立，页面动作只绑定一次。
func initializePages(ctx context.Context, tx *sql.Tx, owner, role int64, fresh bool) error {
	var parent int64
	if fresh {
		if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_menu(id,client,code,title,kind,sort_order,enabled,created_by)
    VALUES($1,'web','m3_identity','用户与权限','directory',30,true,$2)`, idgen.InitAccess(), owner); err != nil {
			return err
		}
	}
	if err := tx.QueryRowContext(ctx, `SELECT id FROM identity.sys_menu WHERE client='web' AND code='m3_identity' AND title='用户与权限'
   AND parent_id IS NULL AND kind='directory' AND enabled AND created_by=$1 FOR SHARE`, owner).Scan(&parent); err != nil {
		return err
	}
	for i, p := range pages {
		shared := !strings.HasPrefix(p.code, "m3_")
		if fresh && !shared {
			id := idgen.InitAccess()
			if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_menu(id,client,code,title,kind,route,parent_id,sort_order,enabled,created_by)
    VALUES($1,'web',$2,$3,'page',$4,$5,$6,true,$7)`, id, p.code, p.title, p.route, parent, (i-1)*10, owner); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_menu_permission(id,client,menu_id,permission_id,created_by)
    SELECT $1,'web',$2,id,$3 FROM identity.sys_permission WHERE client='web' AND code=$4`, idgen.InitAccess(), id, owner, p.action); err != nil {
				return err
			}
		}
		var menu int64
		err := tx.QueryRowContext(ctx, `SELECT m.id FROM identity.sys_menu m
   JOIN identity.sys_menu_permission mp ON (mp.client,mp.menu_id)=(m.client,m.id)
   JOIN identity.sys_permission p ON (p.client,p.id)=(mp.client,mp.permission_id)
   WHERE m.client='web' AND m.code=$1 AND m.title=$2 AND m.route=$3 AND m.kind='page' AND m.enabled AND p.code=$4
   AND (($5 AND m.parent_id IS NULL) OR (NOT $5 AND m.parent_id=$6 AND m.created_by=$7 AND mp.created_by=$7))
   AND (SELECT count(*) FROM identity.sys_menu_permission WHERE menu_id=m.id)=1 FOR SHARE`, p.code, p.title, p.route, p.action, shared, parent, owner).Scan(&menu)
		if err != nil {
			return err
		}
		if fresh {
			if _, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_role_menu(id,client,role_id,menu_id,created_by)
    VALUES($1,'web',$2,$3,$4)`, idgen.InitAccess(), role, menu, owner); err != nil {
				return err
			}
		}
	}
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT count(*)=$3 AND bool_and(rm.created_by IS NOT DISTINCT FROM $2 AND m.code=ANY($4::text[]))
  FROM identity.sys_role_menu rm JOIN identity.sys_menu m ON m.id=rm.menu_id WHERE rm.client='web' AND rm.role_id=$1`, role, owner, len(pages), pageCodes()).Scan(&valid)
	if err != nil || !valid {
		return errMismatch
	}
	return nil
}

// pageCodes 返回初始页面编码，用于核对完整角色菜单集合。
func pageCodes() []string {
	codes := make([]string, 0, len(pages))
	for _, p := range pages {
		codes = append(codes, p.code)
	}
	return codes
}
