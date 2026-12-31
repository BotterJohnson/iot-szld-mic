package preview_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/preview"
)

// TestValidate 拒绝把设备动作伪装成系统动作，写入须显式提供全部字段。
func TestValidate(t *testing.T) {
	zero := int64(0)
	negative := int64(-10)
	// 按端、动作、设备和字段覆盖普通系统、只读及修改场景。
	for _, tc := range []struct {
		client, action string
		device         *int64
		fields         []string
		valid          bool
	}{
		{"web", "account.view", nil, nil, true},
		{"web", "custom.approve", nil, nil, true},
		{"web", "custom.approve", &zero, nil, false},
		{"web", "", nil, nil, false},
		{"other", "account.view", nil, nil, false},
		{"web", "device.read", nil, nil, false},
		{"web", "device.create", nil, []string{"device_no", "name"}, true},
		{"web", "device.import", &zero, []string{"device_no"}, false},
		{"mini", "device.import", nil, []string{"name"}, false},
		{"mini", "device.update", &zero, []string{"sn"}, false},
		{"web", "ota.configure", &zero, nil, true},
		{"web", "device.activate", nil, nil, false},
		{"mini", "device.read", &zero, nil, true},
		{"mini", "device.read", &zero, []string{"name"}, false},
		{"web", "device.update", &negative, nil, false},
		{"web", "device.update", &negative, []string{"name", "name"}, false},
		{"web", "device.update", &negative, []string{""}, false},
		{"web", "device.update", &negative, []string{"name", "is_wifi_config"}, true},
		{"web", "firmware.upgrade", &negative, nil, true},
		{"web", "firmware.unknown", nil, nil, false},
		{"web", "device.unknown", nil, nil, false},
		{"web", "device_catalog.read", nil, nil, true},
		{"web", "device_catalog.write", nil, nil, true},
		{"web", "device_catalog.read", &zero, nil, false},
		{"web", "device_catalog.write", nil, []string{"name"}, false},
		{"mini", "device_catalog.read", nil, nil, false},
		{"mini", "device_catalog.write", nil, nil, false},
		{"web", "device_catalog.delete", nil, nil, false},
	} {
		if preview.Validate(tc.client, tc.action, tc.device, tc.fields) != tc.valid {
			t.Errorf("参数校验不符，测试动作 %q，预期 %t", tc.action, tc.valid)
		}
	}
}

// TestRhythmPreview 设备律动须限定 Web 和目标主键，目录权限不允许传入主键。
func TestRhythmPreview(t *testing.T) {
	var id int64
	for _, action := range []string{"rhythm_device.read", "rhythm_device.send"} {
		if !preview.Validate("web", action, &id, nil) || preview.Validate("web", action, nil, nil) || preview.Validate("mini", action, &id, nil) || preview.Validate("web", action, &id, []string{"id"}) {
			t.Fatal(action)
		}
	}
	if preview.Validate("web", "rhythm_device.unknown", nil, nil) || preview.Validate("web", "rhythm.write", &id, nil) {
		t.Fatal("未拒绝未知动作或错误范围")
	}
}
