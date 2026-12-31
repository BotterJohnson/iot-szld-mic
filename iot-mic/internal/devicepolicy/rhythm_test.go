package devicepolicy

import "testing"

// TestRhythmPolicy 全局编辑、发布、素材和单机操作必须独立授权。
func TestRhythmPolicy(t *testing.T) {
	for _, action := range []string{"rhythm.read", "rhythm.write", "rhythm.publish", "rhythm.refresh", "rhythm_legacy.read", "rhythm_legacy.write", "rhythm_media.read", "rhythm_media.write"} {
		if !System(action) || Scoped(action) {
			t.Fatal(action)
		}
	}
	if System("rhythm.delete") || Scoped("rhythm_legacy.read") {
		t.Fatal("越权动作")
	}
}
