package logic

import "testing"

// TestGrantCeiling 同一目标角色的权限、设备和字段必须全部由同一来源角色覆盖。
func TestGrantCeiling(t *testing.T) {
	a := &roleAuthority{scope: "selected", permissions: map[string]bool{"device.update": true}, devices: map[int64]bool{0: true}, fields: map[string]string{"name": "write"}}
	b := &roleAuthority{scope: "all", permissions: map[string]bool{"device.read": true}, fields: map[string]string{"name": "read"}}
	actor := grantSet{1: a, 2: b}
	target := &roleAuthority{scope: "selected", permissions: map[string]bool{"device.update": true}, devices: map[int64]bool{0: true}, fields: map[string]string{"name": "read"}}
	if !actor.covers(grantSet{3: target}) {
		t.Fatal("写权限应包含读")
	}
	target.devices[-1] = true
	if actor.covers(grantSet{3: target}) {
		t.Fatal("跨角色组合设备与权限")
	}
	delete(target.devices, -1)
	target.permissions["device.read"] = true
	if actor.covers(grantSet{3: target}) {
		t.Fatal("跨角色拼接权限")
	}
	delete(target.permissions, "device.update")
	target.fields["name"] = "write"
	if actor.covers(grantSet{3: target}) {
		t.Fatal("跨角色拼接字段")
	}
	target.fields["name"] = "read"
	target.scope = "all"
	if actor.covers(grantSet{3: target}) {
		t.Fatal("无全部设备授权动作不可授予全部设备")
	}
}
