package model

import (
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// TestDeviceAccess 按同一角色检查整次写入，选中范围不授权新设备，历史主键保留。
func TestDeviceAccess(t *testing.T) {
	a := &pb.DeviceAccess{ActorId: 9, Scopes: []*pb.GrantDeviceScope{
		{DeviceIds: []int64{-3, 0}, ReadableFields: []string{"sn"}, WritableFields: []string{"name"}},
		{DeviceIds: []int64{0}, WritableFields: []string{"sn"}},
	}}
	all, ids := VisibleIDs(a)
	if all || !slices.Equal(ids, []int64{-3, 0}) || !CanRead(a, -3, "sn") || CanAccess(a, 3) || CanAccess(nil, 0) {
		t.Fatal("读取范围不正确")
	}
	if !CanWrite(a, 0, "name") || CanWrite(a, 0, "name", "sn") || CanCreate(a, "name") {
		t.Fatal("不允许跨角色拼接字段或凭部分设备建档")
	}
	a.Scopes = append(a.Scopes, &pb.GrantDeviceScope{All: true, WritableFields: []string{"name", "sn"}})
	if !CanCreate(a, "name", "sn") || !CanWrite(a, -3, "name", "sn") || CanRead(a, 3, "iccid") {
		t.Fatal("全部设备也要独立核对字段")
	}
	a.ActorId = 0
	if CanAccess(a, 0) || CanCreate(a, "sn") {
		t.Fatal("未核验身份不得使用传入范围")
	}
}
