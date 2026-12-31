package model

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// TestFleetPatch 校验档案必填字段、可空字段、零值主键以及清空语义。
func TestFleetPatch(t *testing.T) {
	var zero int64
	code, blank, invalid, long := " 0001 ", " ", "A\x00B", strings.Repeat("名", 129)
	for _, item := range []*pb.FleetFields{nil, {}, {Name: &blank, DeviceNo: &code}, {Name: &long, DeviceNo: &code}, {Name: &code, DeviceNo: &invalid}, {Name: &code, DeviceNo: &code, ModelId: &zero, ClearModel: true}} {
		if _, err := newFleetPatch(item, true); err != fleetBad {
			t.Fatal("接收了不完整或矛盾的建档输入")
		}
	}
	patch, err := newFleetPatch(&pb.FleetFields{DeviceNo: &code, Sn: &blank, ModelId: &zero}, false)
	if err != nil || len(patch.fields) != 3 || patch.values[0] != "0001" || patch.values[1] != nil || patch.values[2] != &zero {
		t.Fatal("前导零、清空或历史主键处理错误")
	}
}

// TestFleetCSV 验证导出时文本标识与电子表格公式保护。
func TestFleetCSV(t *testing.T) {
	for _, value := range []string{"=1+1", "  +1", "-2", "@函数", "0001", "9007199254740993"} {
		if csvText(value) != "'"+value {
			t.Fatal("CSV 值未按文本保护")
		}
	}
	if csvText("设备 01") != "设备 01" || csvText("") != "" {
		t.Fatal("普通值不应改写")
	}
}

// TestFleetImportScope 要求导入至少有一个全设备角色，空范围不应进入逐行写入事务。
func TestFleetImportScope(t *testing.T) {
	access := &pb.DeviceAccess{ActorId: 1, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{1}, WritableFields: []string{"name", "device_no"}}}}
	if _, err := (Fleet{}).ImportFleetDevices(t.Context(), &pb.FleetImportRequest{Access: access, Rows: []*pb.FleetFields{{}}}); err != fleetDenied {
		t.Fatal("指定设备授权不允许建档")
	}
}
