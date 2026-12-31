package grantfields

import "testing"

// TestGrantCatalog 核对目录、最小可写清单以及历史编码只在读取旧授权时兼容。
func TestGrantCatalog(t *testing.T) {
	if len(All()) != 7 {
		t.Fatal("授权目录应只开放七个已审核字段")
	}
	for _, code := range []string{"device_no", "sn", "name", "status", "is_wifi_config", "firmware_version", "last_heartbeat_at"} {
		if !Allowed(code, false) || Allowed(code, true) != (code == "name" || code == "is_wifi_config") {
			t.Fatalf("字段 %s 的读写范围不符", code)
		}
	}
	for _, code := range []string{"macno", "version", "new_version", "heart_status", "iccid", ""} {
		if Allowed(code, false) || Allowed(code, true) {
			t.Fatalf("不应直接授权字段 %q", code)
		}
	}
	if Canonical("macno") != "device_no" || Canonical("version") != "firmware_version" ||
		Canonical("new_version") != "new_version" || Canonical("heart_status") != "heart_status" {
		t.Fatal("仅兼容迁移时已有明确映射的两项历史字段")
	}
}
