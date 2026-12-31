package model

import (
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"maps"
	"slices"
)

// VisibleIDs 聚合本次动作获准的设备，不在这里合并角色字段。空范围必须返回空集。
func VisibleIDs(a *pb.DeviceAccess) (bool, []int64) {
	if a.GetActorId() <= 0 {
		return false, nil
	}
	ids := make(map[int64]struct{})
	for _, role := range a.Scopes {
		if role.GetAll() {
			return true, nil
		}
		for _, id := range role.GetDeviceIds() {
			ids[id] = struct{}{}
		}
	}
	return false, slices.Sorted(maps.Keys(ids))
}

// CanAccess 检查当前动作是否覆盖指定设备，保留历史零主键和负主键。
func CanAccess(a *pb.DeviceAccess, id int64) bool {
	return CanRead(a, id, "")
}

// CanRead 仅在覆盖该设备的授权角色内查询可读字段，空字段只核对范围。
func CanRead(a *pb.DeviceAccess, id int64, field string) bool {
	if a.GetActorId() <= 0 {
		return false
	}
	for _, role := range a.Scopes {
		if (role.GetAll() || slices.Contains(role.GetDeviceIds(), id)) && (field == "" || slices.Contains(role.GetReadableFields(), field) || slices.Contains(role.GetWritableFields(), field)) {
			return true
		}
	}
	return false
}

// CanWrite 要求至少一个覆盖目标设备的角色具有全部提交字段的写权限。
func CanWrite(a *pb.DeviceAccess, id int64, fields ...string) bool {
	return writable(a, &id, fields)
}

// CanCreate 尚无可授权的设备主键时，必须有覆盖全部设备及全部提交字段的角色。
func CanCreate(a *pb.DeviceAccess, fields ...string) bool {
	return writable(a, nil, fields)
}

// writable 写权限不能跨角色取并集，任何遗漏都拒绝整次变更。
func writable(a *pb.DeviceAccess, id *int64, fields []string) bool {
	if a.GetActorId() <= 0 {
		return false
	}
roles:
	for _, role := range a.Scopes {
		if !role.GetAll() && (id == nil || !slices.Contains(role.GetDeviceIds(), *id)) {
			continue
		}
		for _, f := range fields {
			if !slices.Contains(role.GetWritableFields(), f) {
				continue roles
			}
		}
		return true
	}
	return false
}
