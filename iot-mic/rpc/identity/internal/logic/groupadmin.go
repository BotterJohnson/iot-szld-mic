package logic

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// validateGroupParent 在管理写锁内检查同端祖先链；UNION 去重使历史坏环也能终止。
func validateGroupParent(ctx context.Context, tx *sql.Tx, client string, id int64, parent *int64) error {
	if parent == nil {
		return nil
	}
	var valid bool
	err := tx.QueryRowContext(ctx, `WITH RECURSIVE ancestors AS (
        SELECT id,parent_id FROM identity.sys_group WHERE client=$1 AND id=$2
        UNION
        SELECT g.id,g.parent_id FROM identity.sys_group g JOIN ancestors a ON a.parent_id=g.id WHERE g.client=$1
    ) SELECT EXISTS(SELECT 1 FROM ancestors WHERE parent_id IS NULL)
       AND NOT EXISTS(SELECT 1 FROM ancestors WHERE id=$3)`, client, *parent, id).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return status.Error(codes.InvalidArgument, "父组无效或形成循环")
	}
	return nil
}

// groupTextValid 按 V2 字段字符数和首尾空白约束校验编码及名称。
func groupTextValid(text string, limit int) bool {
	return text != "" && strings.TrimSpace(text) == text && utf8.ValidString(text) && utf8.RuneCountInString(text) <= limit && !strings.ContainsAny(text, "\x00\r\n")
}

// replaceGroupUsers 先核实同端账号，再按差集更新，保留未变更关系的创建人和时间。
func replaceGroupUsers(ctx context.Context, tx *sql.Tx, client string, groupID, actorID int64, users []int64) error {
	unique := make(map[int64]struct{}, len(users))
	ids := make([]int64, 0, len(users))
	links := make([]int64, 0, len(users))
	for _, id := range users {
		if _, exists := unique[id]; exists {
			continue
		}
		unique[id] = struct{}{}
		ids = append(ids, id)
		links = append(links, newID())
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM identity.sys_user WHERE client=$1 AND id=ANY($2::bigint[])`, client, ids).Scan(&count); err != nil {
		return err
	}
	if count != len(ids) {
		return status.Error(codes.InvalidArgument, "成员不存在或入口不符")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM identity.sys_user_group WHERE client=$1 AND group_id=$2 AND user_id<>ALL($3::bigint[])`, client, groupID, ids); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user_group(id,client,group_id,user_id,created_by)
        SELECT link_id,$1,$2,user_id,$3 FROM unnest($4::bigint[], $5::bigint[]) AS u(link_id,user_id)
        ON CONFLICT (client,user_id,group_id) DO NOTHING`, client, groupID, actorID, links, ids)
	return err
}
