package logic

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// insertMenu 先验证父链，再按 V2 默认禁用创建，启用必须另行授权。
func insertMenu(ctx context.Context, tx *sql.Tx, id int64, in *pb.MenuAdminCreateMenuRequest) error {
	if in.Code == "" || strings.TrimSpace(in.Code) != in.Code || strings.ContainsAny(in.Code, "\x00\r\n") || utf8.RuneCountInString(in.Code) > 64 {
		return status.Error(codes.InvalidArgument, "菜单编码不合法")
	}
	if err := validateMenuFields(in.Kind, in.Title, in.Route, in.Icon); err != nil {
		return err
	}
	if err := validateMenuParent(ctx, tx, in.Client, id, in.ParentId); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_menu
 (id,client,parent_id,code,title,kind,route,icon,sort_order,created_by,updated_by)
 VALUES ($1,$2,$3,$4,$5,$6,nullif($7,''),nullif($8,''),$9,$10,$10)`, id, in.Client, in.ParentId, in.Code, in.Title, in.Kind, in.Route, in.Icon, in.GetSortOrder(), in.ActorId)
	return err
}

// setMenuEnabled 只改变入口是否开放，保留角色已获得的业务动作。
func setMenuEnabled(ctx context.Context, tx *sql.Tx, actor int64, client string, id int64, enabled bool) (*pb.AdminChange, error) {
	if err := checkGrantMenu(ctx, tx, actor, client, id); err != nil {
		return nil, err
	}
	var old bool
	if err := tx.QueryRowContext(ctx, `SELECT enabled FROM identity.sys_menu WHERE client=$1 AND id=$2`, client, id).Scan(&old); err != nil {
		return nil, err
	}
	if old == enabled {
		return &pb.AdminChange{Summary: "无变更"}, nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE identity.sys_menu SET enabled=$3,updated_at=now(),updated_by=$4 WHERE client=$1 AND id=$2`, client, id, enabled, actor)
	summary := "停用菜单"
	if enabled {
		summary = "启用菜单"
	}
	return &pb.AdminChange{ChangedFields: []string{"enabled"}, Summary: summary}, err
}

// editMenu 保留编码、类型与启停状态，按库内旧值比较实际修改字段。
func editMenu(ctx context.Context, tx *sql.Tx, in *pb.MenuAdminUpdateMenuRequest) (*pb.AdminChange, error) {
	if in.SortOrder == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少排序值")
	}
	if err := checkGrantMenu(ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
		return nil, err
	}
	var old pb.MenuAdminMenu
	err := tx.QueryRowContext(ctx, `SELECT parent_id,kind,title,coalesce(route,''),coalesce(icon,''),sort_order
 FROM identity.sys_menu WHERE client=$1 AND id=$2`, in.Client, in.Id).Scan(&old.ParentId, &old.Kind, &old.Title, &old.Route, &old.Icon, &old.SortOrder)
	if err != nil {
		return nil, err
	}
	if err := validateMenuFields(old.Kind, in.Title, in.Route, in.Icon); err != nil {
		return nil, err
	}
	if err := validateMenuParent(ctx, tx, in.Client, in.Id, in.ParentId); err != nil {
		return nil, err
	}
	var fields []string
	if (old.ParentId == nil) != (in.ParentId == nil) || old.GetParentId() != in.GetParentId() {
		fields = append(fields, "parentId")
	}
	if old.Title != in.Title {
		fields = append(fields, "title")
	}
	if old.Route != in.Route {
		fields = append(fields, "route")
	}
	if old.Icon != in.Icon {
		fields = append(fields, "icon")
	}
	if old.SortOrder != in.GetSortOrder() {
		fields = append(fields, "sortOrder")
	}
	if len(fields) == 0 {
		return &pb.AdminChange{Summary: "无变更"}, nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE identity.sys_menu SET parent_id=$3,title=$4,route=nullif($5,''),icon=nullif($6,''),
 sort_order=$7,updated_by=$8,updated_at=now() WHERE client=$1 AND id=$2`, in.Client, in.Id, in.ParentId, in.Title, in.Route, in.Icon, in.GetSortOrder(), in.ActorId)
	return &pb.AdminChange{ChangedFields: fields, Summary: "编辑菜单"}, err
}
