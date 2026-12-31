package logic

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// validateMenuParent 在同端授权写锁内核对整条祖先链，只有经由目录到达根才允许挂载。
func validateMenuParent(ctx context.Context, tx *sql.Tx, client string, id int64, parentID *int64) error {
	if parentID == nil {
		return nil
	}
	// UNION 去重可令历史环收敛，空集合或无法抵达根节点时一律拒绝。
	var valid bool
	err := tx.QueryRowContext(ctx, `WITH RECURSIVE ancestors(id,parent_id) AS (
 SELECT id,parent_id FROM identity.sys_menu WHERE client=$1 AND id=$2 AND kind='directory'
 UNION
 SELECT m.id,m.parent_id FROM ancestors a
 JOIN identity.sys_menu m ON m.client=$1 AND m.id=a.parent_id AND m.kind='directory'
 )
 SELECT coalesce(bool_or(parent_id IS NULL) AND bool_and(id<>$3),false) FROM ancestors`, client, *parentID, id).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return status.Error(codes.InvalidArgument, "上级菜单不合法")
	}
	return nil
}

var menuRoute = regexp.MustCompile(`^/[a-zA-Z0-9_/.:-]*$`)

// validateMenuFields 校验标题和图标长度；只允许目录或本站页面，拦截跨站链接和路径穿越。
func validateMenuFields(kind, title, route, icon string) error {
	if title == "" || strings.TrimSpace(title) != title || utf8.RuneCountInString(title) > 100 || utf8.RuneCountInString(icon) > 100 || strings.ContainsAny(title+icon, "\x00\r\n") {
		return status.Error(codes.InvalidArgument, "标题或图标不合法")
	}
	if kind == "directory" && route == "" {
		return nil
	}
	if kind != "page" || len(route) > 255 || !menuRoute.MatchString(route) || strings.Contains(route, "//") || strings.Contains(route+"/", "/../") || strings.Contains(route+"/", "/./") {
		return status.Error(codes.InvalidArgument, "菜单类型或页面路由不合法")
	}
	return nil
}
