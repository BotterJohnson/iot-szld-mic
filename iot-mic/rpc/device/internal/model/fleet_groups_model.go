package model

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// lockGroupTree 统一串行化结构和关系写入，避免相向移动在并发下形成多级环。
func (f Fleet) lockGroupTree(ctx context.Context) error {
	_, err := f.Tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(51005,9)")
	return err
}

// checkGroupParent 树锁内追溯目标父级的祖先，全链必须启用且不得含当前分组。
func (f Fleet) checkGroupParent(ctx context.Context, id, parent *int64) error {
	if parent == nil {
		return nil
	}
	var valid bool
	err := f.Tx.QueryRowContext(ctx, `WITH RECURSIVE chain AS (
 SELECT id,parent_id,enabled FROM device.device_group WHERE id=$1
 UNION SELECT p.id,p.parent_id,p.enabled FROM chain c JOIN device.device_group p ON p.id=c.parent_id)
 SELECT coalesce(bool_and(enabled AND id IS DISTINCT FROM $2::bigint) AND bool_or(parent_id IS NULL),false) FROM chain`, *parent, id).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return fleetMismatch
	}
	return nil
}

// fleetGroups 系统目录不返回成员。按设备读取时仅列直接所属组，绝不通过组反推授权。
func (f Fleet) fleetGroups(ctx context.Context, id *int64) (*pb.FleetGroups, error) {
	rows, err := f.Tx.QueryContext(ctx, `SELECT id,code,name,parent_id,enabled FROM device.device_group g
 WHERE $1::bigint IS NULL OR EXISTS (SELECT FROM device.device_group_member m WHERE m.device_id=$1 AND m.group_id=g.id)
 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.FleetGroups{}
	for rows.Next() {
		item := &pb.FleetGroup{}
		if err = rows.Scan(&item.Id, &item.Code, &item.Name, &item.ParentId, &item.Enabled); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, item)
	}
	return out, rows.Err()
}

// ListFleetGroups 返回各分组和直接父级供客户端构造目录树。
func (f Fleet) ListFleetGroups(ctx context.Context, _ *pb.FleetDirectoryRequest) (*pb.FleetGroups, error) {
	return f.fleetGroups(ctx, nil)
}

// CreateFleetGroup 新建根组或启用祖先下的子组，编码按目录全局唯一。
func (f Fleet) CreateFleetGroup(ctx context.Context, in *pb.FleetGroupCreateRequest) (*pb.FleetResult, error) {
	code, name := strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if !fleetText(code, 64) || !fleetText(name, 100) || in.Enabled == nil {
		return nil, fleetBad
	}
	if err := f.lockGroupTree(ctx); err != nil {
		return nil, err
	}
	if err := f.checkGroupParent(ctx, nil, in.ParentId); err != nil {
		return nil, err
	}
	id := idgen.Device()
	if _, err := f.Tx.ExecContext(ctx, `INSERT INTO device.device_group(id,parent_id,code,name,enabled) VALUES ($1,$2,$3,$4,$5)`, id, in.ParentId, code, name, *in.Enabled); err != nil {
		return nil, err
	}
	return &pb.FleetResult{Id: id, ChangedFields: []string{"parent_id", "code", "name", "enabled"}}, nil
}

// sameFleetID 区分空关联和历史零值主键。
func sameFleetID(left, right *int64) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

// UpdateFleetGroup 仅改变直接父级，既有成员关系和设备访问权限不跟随组移动。
func (f Fleet) UpdateFleetGroup(ctx context.Context, in *pb.FleetGroupUpdateRequest) (*pb.FleetResult, error) {
	name := strings.TrimSpace(in.Name)
	if in.Id == nil || in.Enabled == nil || !fleetText(name, 100) {
		return nil, fleetBad
	}
	if err := f.lockGroupTree(ctx); err != nil {
		return nil, err
	}
	var parent *int64
	var old string
	var enabled bool
	if err := f.Tx.QueryRowContext(ctx, "SELECT parent_id,name,enabled FROM device.device_group WHERE id=$1 FOR UPDATE", *in.Id).Scan(&parent, &old, &enabled); err != nil {
		return nil, err
	}
	out := &pb.FleetResult{Id: *in.Id}
	if !sameFleetID(parent, in.ParentId) {
		if err := f.checkGroupParent(ctx, in.Id, in.ParentId); err != nil {
			return nil, err
		}
		out.ChangedFields = append(out.ChangedFields, "parent_id")
	}
	if old != name {
		out.ChangedFields = append(out.ChangedFields, "name")
	}
	if enabled != *in.Enabled {
		out.ChangedFields = append(out.ChangedFields, "enabled")
	}
	if len(out.ChangedFields) > 0 {
		if _, err := f.Tx.ExecContext(ctx, `UPDATE device.device_group SET parent_id=$2,name=$3,enabled=$4,updated_at=clock_timestamp() WHERE id=$1`, *in.Id, in.ParentId, name, *in.Enabled); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// GetFleetGroups 核验单台设备范围后列出其直接分组。
func (f Fleet) GetFleetGroups(ctx context.Context, in *pb.FleetTargetRequest) (*pb.FleetGroups, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	if _, _, err := f.lockDevice(ctx, *in.Id); err != nil {
		return nil, err
	}
	return f.fleetGroups(ctx, in.Id)
}

// SetFleetGroups 先验齐全部新增组再增删差集，已有停用组可保留，空清单移出所有组。
func (f Fleet) SetFleetGroups(ctx context.Context, in *pb.FleetMembersRequest) (*pb.FleetResult, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	if len(in.GroupIds) > 200 {
		return nil, fleetBad
	}
	if err := f.lockGroupTree(ctx); err != nil {
		return nil, err
	}
	if _, _, err := f.lockDevice(ctx, *in.Id); err != nil {
		return nil, err
	}
	groups := slices.Clone(in.GroupIds)
	slices.Sort(groups)
	groups = slices.Compact(groups)
	var added []int64
	err := f.Tx.QueryRowContext(ctx, `SELECT ARRAY(SELECT unnest($1::bigint[]) EXCEPT SELECT group_id FROM device.device_group_member WHERE device_id=$2)`, groups, *in.Id).Scan(&added)
	if err != nil {
		return nil, err
	}
	if len(added) > 0 {
		var usable int
		err = f.Tx.QueryRowContext(ctx, `WITH RECURSIVE usable AS (
   SELECT id FROM device.device_group WHERE parent_id IS NULL AND enabled
   UNION SELECT g.id FROM device.device_group g JOIN usable u ON u.id=g.parent_id WHERE g.enabled)
   SELECT count(*) FROM usable WHERE id=ANY($1::bigint[])`, added).Scan(&usable)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fleetMismatch
		}
		if err != nil {
			return nil, err
		}
		if usable != len(added) {
			return nil, fleetMismatch
		}
	}
	removed, err := f.Tx.ExecContext(ctx, `DELETE FROM device.device_group_member WHERE device_id=$1
 AND NOT group_id=ANY(coalesce($2::bigint[],'{}'))`, *in.Id, groups)
	if err != nil {
		return nil, err
	}
	if len(added) == 0 {
		return fleetApplied(removed, *in.Id, "group_ids")
	}
	ids := make([]int64, len(added))
	for i := range ids {
		ids[i] = idgen.Device()
	}
	if _, err = f.Tx.ExecContext(ctx, `INSERT INTO device.device_group_member(id,group_id,device_id)
 SELECT i,g,$3 FROM unnest($1::bigint[],$2::bigint[]) AS new_members(i,g)`, ids, added, *in.Id); err != nil {
		return nil, err
	}
	return &pb.FleetResult{Id: *in.Id, ChangedFields: []string{"group_ids"}}, nil
}
