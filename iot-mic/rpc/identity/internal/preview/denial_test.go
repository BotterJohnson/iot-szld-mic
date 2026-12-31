package preview_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/preview"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// TestDeniedState 验证停用、未验证、空授权、无权和禁用动作的原因互不混淆。
func TestDeniedState(t *testing.T) {
	req := &pb.PreviewPermissionRequest{Client: "mini", Action: "custom.view"}
	s := preview.Snapshot{}
	// 依次变更合成账号状态，每一步都必须拒绝且不能给出有效字段。
	check := func(reason string) {
		t.Helper()
		out := s.Decide(req)
		if out.Allowed || out.ReasonCode != reason || len(out.ReadableFields) != 0 || len(out.WritableFields) != 0 {
			t.Errorf("预期拒绝原因 %s，得到 %s", reason, out.ReasonCode)
		}
	}
	check("account_disabled")
	s.Enabled = true
	check("mobile_unverified")
	s.MobileVerified = true
	check("action_unavailable")
	s.ActionEnabled = true
	check("no_effective_role")
	s.Roles = []*pb.PreviewRole{{ScopeMatched: true}}
	check("action_denied")
	s.Roles[0].ActionMatched = true
	if !s.Decide(req).Allowed {
		t.Fatal("普通动作不应受设备范围限制")
	}
}
