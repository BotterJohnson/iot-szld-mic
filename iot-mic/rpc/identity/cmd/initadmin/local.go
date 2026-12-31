package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

// grant 是一个明确的 Web 动作，页面型动作额外绑定唯一菜单。
type grant struct {
	resource, action, name string
	menuCode, title, route string
	order                  int
	permissionID, menuID   int64
}

// saveLocalAccounts 仅使用项目本机开发库。账号、角色和组始终新增，任一冲突则整批回滚。
func saveLocalAccounts(ctx context.Context, users []account, beforeCommit func() error) error {
	db, err := localdev.OpenDB()
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("无法连接本机开发库，请检查本地配置")
	}
	defer tx.Rollback()

	grants := []grant{
		{resource: "account", action: "view", name: "查看个人主页", menuCode: "account", title: "个人主页", route: "/account", order: 10},
		{resource: "login_log", action: "view", name: "查看登录记录", menuCode: "login-records", title: "登录记录", route: "/account/login-records", order: 20},
		{resource: "login_log", action: "source", name: "显示来源网络"},
	}
	for i := range grants {
		if err := grants[i].prepare(ctx, tx); err != nil {
			return errors.New("无法初始化权限或菜单，请检查 V2 结构和已有定义是否冲突")
		}
	}
	for _, user := range users {
		if err := user.insert(ctx, tx, grants); err != nil {
			return errors.New("账号或授权写入失败，请检查是否已有同名账号、角色或组")
		}
	}
	if beforeCommit != nil {
		if err := beforeCommit(); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return errors.New("初始化提交结果未确认，请先核对开发库及凭据文件，勿直接重试")
	}
	return nil
}

// prepare 仅复用逐项匹配的权限和页面；对已有菜单不新增权限，定义不符时由唯一约束拒绝。
func (g *grant) prepare(ctx context.Context, tx *sql.Tx) error {
	code := g.resource + "." + g.action
	err := tx.QueryRowContext(ctx, `SELECT id FROM identity.sys_permission
        WHERE client='web' AND code=$1 AND resource=$2 AND action=$3 AND name=$4 AND enabled FOR SHARE`,
		code, g.resource, g.action, g.name).Scan(&g.permissionID)
	if errors.Is(err, sql.ErrNoRows) {
		g.permissionID = idgen.InitAdmin()
		_, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_permission(id,client,code,resource,action,name,enabled)
            VALUES ($1,'web',$2,$3,$4,$5,true)`, g.permissionID, code, g.resource, g.action, g.name)
	}
	if err != nil || g.menuCode == "" {
		return err
	}
	err = tx.QueryRowContext(ctx, `SELECT m.id FROM identity.sys_menu m
        WHERE m.client='web' AND m.code=$1 AND m.title=$2 AND m.route=$3 AND m.sort_order=$4
          AND m.enabled AND m.kind='page' AND m.parent_id IS NULL AND m.icon IS NULL
          AND (SELECT array_agg(mp.permission_id) FROM identity.sys_menu_permission mp
               WHERE mp.client='web' AND mp.menu_id=m.id) = ARRAY[$5::bigint] FOR SHARE`,
		g.menuCode, g.title, g.route, g.order, g.permissionID).Scan(&g.menuID)
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	g.menuID = idgen.InitAdmin()
	_, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_menu(id,client,code,title,kind,route,sort_order,enabled)
        VALUES ($1,'web',$2,$3,'page',$4,$5,true)`, g.menuID, g.menuCode, g.title, g.route, g.order)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_menu_permission(id,client,menu_id,permission_id)
        VALUES ($1,'web',$2,$3)`, idgen.InitAdmin(), g.menuID, g.permissionID)
	return err
}

// insert 创建用户及独立角色。禁用账号无角色，所有角色都没有设备访问范围。
func (u account) insert(ctx context.Context, tx *sql.Tx, grants []grant) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user(id,client,username,display_name,password_hash,enabled)
        VALUES ($1,'web',$2,$3,$4,$5)`, u.id, u.username, u.displayName, u.hash, u.enabled)
	if err != nil || !u.enabled {
		return err
	}
	roleID := idgen.InitAdmin()
	_, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_role(id,client,code,name,device_scope,enabled)
        VALUES ($1,'web',$2,$3,'none',true)`, roleID, u.roleCode, u.roleName)
	if err != nil {
		return err
	}
	for _, g := range grants {
		if g.resource == "login_log" && (!u.pages || g.action == "source" && !u.source) {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id)
            VALUES ($1,'web',$2,$3)`, idgen.InitAdmin(), roleID, g.permissionID); err != nil {
			return err
		}
		if g.menuCode != "" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_menu(id,client,role_id,menu_id)
                VALUES ($1,'web',$2,$3)`, idgen.InitAdmin(), roleID, g.menuID); err != nil {
				return err
			}
		}
	}
	if !u.group {
		_, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user_role(id,client,user_id,role_id)
            VALUES ($1,'web',$2,$3)`, idgen.InitAdmin(), u.id, roleID)
		return err
	}
	groupID := idgen.InitAdmin()
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_group(id,client,code,name,enabled)
        VALUES ($1,'web','m2_users','联调用户组',true)`, groupID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_group_role(id,client,group_id,role_id)
        VALUES ($1,'web',$2,$3)`, idgen.InitAdmin(), groupID, roleID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user_group(id,client,user_id,group_id)
        VALUES ($1,'web',$2,$3)`, idgen.InitAdmin(), u.id, groupID)
	return err
}
