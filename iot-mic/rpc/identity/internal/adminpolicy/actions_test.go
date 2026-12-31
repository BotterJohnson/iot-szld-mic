package adminpolicy

import (
	"slices"
	"testing"
)

// TestAdministratorActions 完整管理员必须具有全部独立管理动作，不能混入设备业务权限。
func TestAdministratorActions(t *testing.T) {
	actions := Actions()
	if len(actions) != 36 || !slices.Contains(actions, "user.reset_password") || !slices.Contains(actions, "device_scope.all") || !slices.Contains(actions, "account.view") || slices.Contains(actions, "device.update") {
		t.Fatalf("管理动作集合错误，数量 %d", len(actions))
	}
	slices.Sort(actions)
	if len(slices.Compact(actions)) != 36 {
		t.Fatal("重复的管理动作")
	}
}
