package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// validateGrantScope 拒绝缺失清单、互斥范围和重复设备，selected 空集表示拒绝全部。
func validateGrantScope(in *pb.GrantAdminReplaceScopeRequest) error {
	if in.GetDevices() == nil {
		return status.Error(codes.InvalidArgument, "缺少设备清单")
	}
	ids := in.Devices.DeviceIds
	switch in.DeviceScope {
	case "none", "all":
		if len(ids) != 0 {
			return status.Error(codes.InvalidArgument, "范围与设备清单冲突")
		}
	case "selected":
		seen := make(map[int64]bool, len(ids))
		for _, id := range ids {
			if seen[id] {
				return status.Error(codes.InvalidArgument, "设备重复")
			}
			seen[id] = true
		}
	default:
		return status.Error(codes.InvalidArgument, "设备范围错误")
	}
	return nil
}

// readGrantScope 单条查询读取一致的范围和清单，区分无此角色与空清单。
func readGrantScope(ctx context.Context, q adminQuery, client string, roleID int64) (*pb.GrantAdminDeviceScopeReply, error) {
	rows, err := q.QueryContext(ctx, `SELECT r.device_scope,d.device_id
 FROM identity.sys_role r LEFT JOIN identity.sys_role_device d
 ON (r.client,r.id)=(d.client,d.role_id) AND r.device_scope='selected'
 WHERE r.client=$1 AND r.id=$2 ORDER BY d.device_id`, client, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.GrantAdminDeviceScopeReply{}
	for rows.Next() {
		var id sql.NullInt64
		if err := rows.Scan(&out.DeviceScope, &id); err != nil {
			return nil, err
		}
		if id.Valid {
			out.DeviceIds = append(out.DeviceIds, id.Int64)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out.DeviceScope == "" {
		return nil, sql.ErrNoRows
	}
	return out, nil
}

// saveGrantScope 在同一事务中更新范围并批量替换设备，切换为 none 或 all 时清除原清单。
func saveGrantScope(ctx context.Context, tx *sql.Tx, in *pb.GrantAdminReplaceScopeRequest) error {
	var roleID int64
	if err := tx.QueryRowContext(ctx, `UPDATE identity.sys_role SET device_scope=$3,updated_at=now(),updated_by=$4
 WHERE client=$1 AND id=$2 RETURNING id`, in.Client, in.RoleId, in.DeviceScope, in.ActorId).Scan(&roleID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM identity.sys_role_device WHERE client=$1 AND role_id=$2`, in.Client, roleID); err != nil {
		return err
	}
	devices := in.Devices.DeviceIds
	if len(devices) == 0 {
		return nil
	}
	ids := make([]int64, len(devices))
	for i := range ids {
		ids[i] = newID()
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_device(id,client,role_id,device_id,created_by)
 SELECT id,$1,$2,device_id,$3 FROM unnest($4::bigint[],$5::bigint[]) AS d(id,device_id)`, in.Client, roleID, in.ActorId, ids, devices)
	return err
}
