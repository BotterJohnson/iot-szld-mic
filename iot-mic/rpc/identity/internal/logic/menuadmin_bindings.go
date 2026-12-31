package logic

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// menuRelation 只保存服务端固定的关系表和字段，所有请求值都通过 SQL 参数传入。
type menuRelation struct {
	table, owner, target, field string
}

var (
	roleActions      = menuRelation{"sys_role_permission", "role", "permission", "permissionIds"}
	roleEntries      = menuRelation{"sys_role_menu", "role", "menu", "menuIds"}
	menuRequirements = menuRelation{"sys_menu_permission", "menu", "permission", "permissionIds"}
)

// read 用左连接区分不存在的主体和空授权，页面要求只适用于页面。
func (r menuRelation) read(ctx context.Context, q adminQuery, client string, owner int64) ([]int64, error) {
	stmt := `SELECT b.` + r.target + `_id FROM identity.sys_` + r.owner + ` o
 LEFT JOIN identity.` + r.table + ` b ON b.client=o.client AND b.` + r.owner + `_id=o.id
 WHERE o.client=$1 AND o.id=$2`
	if r == menuRequirements {
		stmt += " AND o.kind='page'"
	}
	rows, err := q.QueryContext(ctx, stmt+" ORDER BY 1", client, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id sql.NullInt64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if ids == nil {
			ids = []int64{}
		}
		if id.Valid {
			ids = append(ids, id.Int64)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if ids == nil {
		return nil, sql.ErrNoRows
	}
	return ids, nil
}

// validateTargets 先批量校验同端目标并对照变更前的动作权限，不能通过给自己加角色权限扩大授权上限。
func (r menuRelation) validateTargets(ctx context.Context, tx *sql.Tx, actor int64, client string, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	grants, err := actorGrants(ctx, tx, actor)
	if err != nil {
		return err
	}
	full := grants.full()
	rows, err := tx.QueryContext(ctx, `SELECT code FROM identity.sys_`+r.target+` WHERE client=$1 AND id=ANY($2::bigint[])`, client, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return err
		}
		if r.target == "permission" && !full && !grants.has(code) {
			return status.Error(codes.PermissionDenied, "超出可授予范围")
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count != len(ids) {
		return status.Error(codes.InvalidArgument, "关联目标无效")
	}
	return nil
}

// replace 在管理事务内仅增删差集，未变化行保留原创建人和时间，最后按实际关系复核。
func (r menuRelation) replace(ctx context.Context, tx *sql.Tx, actor int64, client string, owner int64, ids []int64) (*pb.AdminChange, error) {
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	if len(slices.Compact(sorted)) != len(ids) {
		return nil, status.Error(codes.InvalidArgument, "关联编号重复")
	}
	before, err := r.read(ctx, tx, client, owner)
	if err != nil {
		return nil, err
	}
	check := checkGrantRole
	if r == menuRequirements {
		check = checkGrantMenu
	}
	if err := check(ctx, tx, actor, client, owner); err != nil {
		return nil, err
	}
	if err := r.validateTargets(ctx, tx, actor, client, sorted); err != nil {
		return nil, err
	}
	add, remove := adminDelta(before, sorted)
	if len(add) == 0 && len(remove) == 0 {
		return &pb.AdminChange{Summary: "无变更"}, nil
	}
	if len(remove) > 0 {
		_, err = tx.ExecContext(ctx, `DELETE FROM identity.`+r.table+` WHERE client=$1 AND `+r.owner+`_id=$2 AND `+r.target+`_id=ANY($3::bigint[])`, client, owner, remove)
		if err != nil {
			return nil, err
		}
	}
	if len(add) > 0 {
		keys := make([]int64, len(add))
		for i := range keys {
			keys[i] = newID()
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO identity.`+r.table+`(id,client,`+r.owner+`_id,`+r.target+`_id,created_by)
   SELECT k,$1,$2,v,$3 FROM unnest($4::bigint[],$5::bigint[]) AS links(k,v)`, client, owner, actor, keys, add)
		if err != nil {
			return nil, err
		}
	}
	if err := check(ctx, tx, actor, client, owner); err != nil {
		return nil, err
	}
	after, err := r.read(ctx, tx, client, owner)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(after, sorted) {
		return nil, status.Error(codes.Aborted, "授权变更冲突")
	}
	added, removed := adminDelta(before, after)
	return &pb.AdminChange{ChangedFields: []string{r.field}, AddedIds: added, RemovedIds: removed, Summary: fmt.Sprintf("新增 %d 项，移除 %d 项", len(added), len(removed))}, nil
}
