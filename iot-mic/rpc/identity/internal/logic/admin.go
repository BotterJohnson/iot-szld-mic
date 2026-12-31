package logic

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// newID 与自助注册共用身份服务节点，同一进程由同一雪花生成器去重。
func newID() int64 { return idgen.Identity() }

// adminDelta 对比事务前后的关联 ID 集合，审计结果去重并按 ID 升序输出。
func adminDelta(before, after []int64) (added, removed []int64) {
	original, current := make(map[int64]bool, len(before)), make(map[int64]bool, len(after))
	for _, id := range before {
		original[id] = true
	}
	for _, id := range after {
		current[id] = true
	}
	for id := range current {
		if !original[id] {
			added = append(added, id)
		}
	}
	for id := range original {
		if !current[id] {
			removed = append(removed, id)
		}
	}
	slices.Sort(added)
	slices.Sort(removed)
	return added, removed
}

// adminError 将存储错误转换为公开状态，拒绝透出 SQL、约束名或用户值。
func adminError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "记录不存在")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "请求超时")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "请求已取消")
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return status.Error(codes.AlreadyExists, "记录已存在")
		case "23503", "40001", "40P01":
			return status.Error(codes.FailedPrecondition, "关联关系或并发状态冲突")
		case "23502", "23514", "22001", "22P02", "22003":
			return status.Error(codes.InvalidArgument, "参数不符合约束")
		}
	}
	return status.Error(codes.Unavailable, "身份服务暂不可用")
}

// adminRead 对后台管理读取独立复核 Web 操作者和被管理的入口。
func adminRead(ctx context.Context, s *svc.ServiceContext, actorID int64, action, client string) error {
	if s == nil || s.DB == nil {
		return adminError(sql.ErrConnDone)
	}
	return requireAdminAction(ctx, s.DB, actorID, action, client)
}

// adminQuery 复用连接池和事务的相同权限校验，写事务不额外获取连接。
type adminQuery interface {
	// QueryRowContext 返回单次授权检查。
	QueryRowContext(context.Context, string, ...any) *sql.Row
	// QueryContext 按角色读取动作、范围与字段。
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// requireAdminAction 操作者固定取 Web 账号，管理小程序须同时具备入口权限和业务动作。
func requireAdminAction(ctx context.Context, q adminQuery, actorID int64, action, client string) error {
	if client != "web" && client != "mini" {
		return status.Error(codes.InvalidArgument, "入口无效")
	}
	if !slices.Contains(adminpolicy.Actions(), action) {
		return status.Error(codes.PermissionDenied, "无管理权限")
	}
	var ok bool
	err := q.QueryRowContext(ctx, `SELECT coalesce(bool_or(p.code=$2),false)
      AND ($3='web' OR coalesce(bool_or(p.code='mini.manage'),false))
      FROM identity.effective_role e
      JOIN identity.sys_role_permission rp ON (rp.client,rp.role_id)=(e.client,e.role_id)
      JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id)
      WHERE e.client='web' AND e.user_id=$1 AND p.enabled`, actorID, action, client).Scan(&ok)
	if err != nil {
		return adminError(err)
	}
	if !ok {
		return status.Error(codes.PermissionDenied, "无管理权限")
	}
	return nil
}

// adminWrite 任一业务校验失败均回滚，只有数据库提交成功才向调用者返回成功。
func adminWrite(ctx context.Context, s *svc.ServiceContext, actorID int64, action, client string, fn func(*sql.Tx) error) error {
	if s == nil || s.DB == nil {
		return adminError(sql.ErrConnDone)
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return adminError(err)
	}
	defer tx.Rollback()
	if err = adminWriteTx(ctx, tx, actorID, action, client, fn); err != nil {
		return err
	}
	return adminError(tx.Commit())
}

// adminWriteTx 所有管理写使用同一把事务锁，等待者拿锁后在新语句重新读取授权。
// 这同时串行化祖先链校验、角色授权和最后一名管理员检查。
func adminWriteTx(ctx context.Context, tx *sql.Tx, actorID int64, action, client string, fn func(*sql.Tx) error) error {
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(72911, 1)"); err != nil {
		return adminError(err)
	}
	if err := requireAdminAction(ctx, tx, actorID, action, client); err != nil {
		return err
	}
	before, err := actorGrants(ctx, tx, actorID)
	if err != nil {
		return adminError(err)
	}
	if err = fn(tx); err != nil {
		return adminError(err)
	}
	if !before.full() {
		after, err := actorGrants(ctx, tx, actorID)
		if err != nil {
			return adminError(err)
		}
		if !before.within(after) {
			return status.Error(codes.PermissionDenied, "不可提升自身权限")
		}
	}
	return requireRemainingAdmin(ctx, tx)
}

// requireRemainingAdmin 至少保留一名可登录且通过有效角色拥有全部管理动作的 Web 账号。
func requireRemainingAdmin(ctx context.Context, tx *sql.Tx) error {
	return requireAdminWithActions(ctx, tx, adminpolicy.Actions())
}

// requireAdminWithActions 只检查完整授权候选，沿用登录摘要格式及会话对正 ID 的要求。
// 目标账号仍可使用有符号 ID，不能签发会话的账号不计入可用管理员。
func requireAdminWithActions(ctx context.Context, tx *sql.Tx, actions []string) error {
	rows, err := tx.QueryContext(ctx, `SELECT u.username,u.password_hash FROM identity.sys_user u
      WHERE u.client='web' AND u.id>0 AND u.enabled AND coalesce(u.password_hash,'')<>''
      AND u.id IN (
        SELECT e.user_id FROM identity.effective_role e
        JOIN identity.sys_role_permission rp ON (rp.client,rp.role_id)=(e.client,e.role_id)
        JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id)
        WHERE e.client='web' AND p.enabled AND p.code=ANY($1::text[])
        GROUP BY e.user_id HAVING count(DISTINCT p.code)=$2)`, actions, len(actions))
	if err != nil {
		return adminError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var username, hash string
		if err := rows.Scan(&username, &hash); err != nil {
			return adminError(err)
		}
		if username != "" && strings.TrimSpace(username) == username && password.Usable(hash) {
			return adminError(rows.Close())
		}
	}
	if err := rows.Err(); err != nil {
		return adminError(err)
	}
	return status.Error(codes.FailedPrecondition, "须保留至少一名有效管理员")
}
