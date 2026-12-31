package preview_test

import (
	"github.com/BotterJohnson/iot-szld-mic/internal/devicepolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/preview"
	"testing"
)

// TestPlatformActions 系统管理动作只允许后台角色单独授权，禁止附加设备或字段范围。
func TestPlatformActions(t *testing.T) {
	var id int64
	for _, action := range []string{"platform_dict.read",
		"platform_dict.write",
		"platform_config.read",
		"platform_config.write",
		"platform_file.read",
		"platform_file.category",
		"platform_file.upload",
		"platform_file.download",
		"platform_file.delete",
		"platform_file.all",
		"platform_job.read",
		"platform_job.write",
		"platform_job.run",
		"platform_job_log.read",
		"platform_retention.manage",
		"platform_login.read",
		"platform_operation.read",
		"platform_monitor.read",
		"platform_notice.read",
		"platform_notice.write",
		"platform_notice.publish",
		"platform_inbox.read",
		"platform_inbox.mark"} {
		if !devicepolicy.System(action) || devicepolicy.Scoped(action) || !preview.Validate("web", action, nil, nil) || preview.Validate("mini", action, nil, nil) || preview.Validate("web", action, &id, nil) || preview.Validate("web", action, nil, []string{"name"}) {
			t.Fatal(action)
		}
	}
	if preview.Validate("web", "platform_file.export", nil, nil) {
		t.Fatal("放行了未定义的平台动作")
	}
}
