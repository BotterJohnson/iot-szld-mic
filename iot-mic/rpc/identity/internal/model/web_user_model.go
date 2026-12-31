package model

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// WebDB 复用标准库连接池和事务的查询接口，本地集成测试可在同一事务内强制回滚。
type WebDB interface {
	// ExecContext 执行账号写入。
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	// QueryRowContext 查询一条登录凭据。
	QueryRowContext(context.Context, string, ...any) *sql.Row
	// QueryContext 查询当前账号的授权集合。
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// WebUsers 将密码校验与授权查询分开，避免在普通请求读取密码摘要。
type WebUsers struct{ DB WebDB }

// CreatePending 只插入停用的 Web 账号。由大小写不敏感的唯一索引仲裁并发注册，绝不覆盖已有记录。
func (w WebUsers) CreatePending(ctx context.Context, username, hash string) (bool, error) {
	// 注册与管理动作共用身份服务生成器，不在请求中分配节点。
	result, err := w.DB.ExecContext(ctx, `INSERT INTO identity.sys_user
        (id,client,username,display_name,password_hash,enabled)
        VALUES ($1,'web',$2::text,$2::text,$3,false)
        ON CONFLICT (client, lower(username)) WHERE username IS NOT NULL DO NOTHING`,
		idgen.Identity(), username, hash)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// Credentials 沿用 V2 的大小写不敏感唯一索引，停用和无密码账号也走等成本校验。
func (w WebUsers) Credentials(ctx context.Context, username string) (int64, string, error) {
	var id int64
	var hash string
	err := w.DB.QueryRowContext(ctx, `SELECT id,coalesce(password_hash,'') FROM identity.sys_user
        WHERE client='web' AND lower(username)=lower($1)`, username).Scan(&id, &hash)
	return id, hash, err
}

// WithCurrentCredentials 在登录初验完成后短暂持有用户行共享锁，保证签发会话与停用、重置互斥。
// 本地事务测试复用外层事务，不在此处提交。
func (w WebUsers) WithCurrentCredentials(ctx context.Context, id int64, hash string, issue func() error) error {
	if tx, ok := w.DB.(*sql.Tx); ok {
		return issueWithLock(ctx, tx, id, hash, issue)
	}
	db, ok := w.DB.(*sql.DB)
	if !ok {
		return sql.ErrConnDone
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := issueWithLock(ctx, tx, id, hash, issue); err != nil {
		return err
	}
	return tx.Commit()
}

// issueWithLock 等待在先写入结束后复核启用状态和密码摘要，凭据已变更时拒绝旧登录请求。
func issueWithLock(ctx context.Context, tx *sql.Tx, id int64, hash string, issue func() error) error {
	var current string
	err := tx.QueryRowContext(ctx, `SELECT password_hash FROM identity.sys_user
		WHERE client='web' AND id=$1 AND enabled AND password_hash IS NOT NULL FOR SHARE`, id).Scan(&current)
	if err != nil {
		return err
	}
	if current != hash {
		return sql.ErrNoRows
	}
	return issue()
}

// 一条语句读取同一快照。V2 effective_role 已合并直接和启用组授权。
// visible_page 按同一角色核验页面权限；登录记录与来源网络授权独立于菜单显隐。
// 从根向下只走启用目录，再从授权页面向上补齐目录，循环、孤立和停用分支均不可见。
const profileQuery = `
WITH RECURSIVE roles AS (
    SELECT r.id,r.code FROM identity.effective_role e
    JOIN identity.sys_role r ON (r.client,r.id)=(e.client,e.role_id)
    WHERE e.client='web' AND e.user_id=$1
), grants AS (
    SELECT r.id AS role_id,p.id AS permission_id,p.code FROM roles r
    JOIN identity.sys_role_permission rp ON rp.client='web' AND rp.role_id=r.id
    JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id) AND p.enabled
), tree AS (
    SELECT id,parent_id,code,kind FROM identity.sys_menu
    WHERE client='web' AND parent_id IS NULL AND enabled
    UNION ALL
    SELECT m.id,m.parent_id,m.code,m.kind FROM identity.sys_menu m
    JOIN tree t ON m.parent_id=t.id AND t.kind='directory'
    WHERE m.client='web' AND m.enabled
), visible(id) AS (
    SELECT t.id FROM tree t JOIN identity.visible_page p ON p.menu_id=t.id
    WHERE p.client='web' AND p.user_id=$1
    UNION
    SELECT t.parent_id FROM visible v JOIN tree t ON t.id=v.id WHERE t.parent_id IS NOT NULL
), entries AS (
    SELECT 'role' AS kind,code,'' AS parent,'' AS title,'' AS route,'' AS icon,0 AS sort_order,id FROM roles
    UNION ALL
    SELECT DISTINCT 'permission',g.code,'','','','',0,g.permission_id FROM grants g
    WHERE g.code <> 'login_log.source' OR EXISTS (
        SELECT 1 FROM grants v WHERE v.role_id=g.role_id AND v.code='login_log.view'
    )
    UNION ALL
    SELECT m.kind,m.code,coalesce(t.code,''),m.title,coalesce(m.route,''),coalesce(m.icon,''),m.sort_order,m.id
    FROM visible v JOIN identity.sys_menu m ON m.id=v.id AND m.client='web'
    LEFT JOIN tree t ON t.id=m.parent_id
)
SELECT u.username,u.display_name,coalesce(e.kind,''),coalesce(e.code,''),coalesce(e.parent,''),
       coalesce(e.title,''),coalesce(e.route,''),coalesce(e.icon,''),coalesce(e.sort_order,0)
FROM identity.sys_user u LEFT JOIN entries e ON true
WHERE u.client='web' AND u.id=$1 AND u.enabled
ORDER BY e.sort_order,e.id`

// Profile 保留启用账号的空授权快照，便于本人刷新；停用账号直接返回无记录。
func (w WebUsers) Profile(ctx context.Context, id int64) (*pb.Profile, error) {
	rows, err := w.DB.QueryContext(ctx, profileQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	p := &pb.Profile{UserId: id}
	for rows.Next() {
		var m pb.Menu
		if err := rows.Scan(&p.Username, &p.DisplayName, &m.Kind, &m.Code, &m.ParentCode, &m.Title, &m.Route, &m.Icon, &m.SortOrder); err != nil {
			return nil, err
		}
		switch m.Kind {
		case "role":
			p.Roles = append(p.Roles, m.Code)
		case "permission":
			p.Permissions = append(p.Permissions, m.Code)
		case "directory", "page":
			p.Menus = append(p.Menus, &m)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if p.Username == "" {
		return nil, sql.ErrNoRows
	}
	return p, nil
}
