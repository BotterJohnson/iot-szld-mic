package errtrace_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
)

// TestAvatarIdentityReasons 身份服务仅记录固定头像失败原因，链接、对象键与读取令牌不得作为原因。
func TestAvatarIdentityReasons(t *testing.T) {
	for _, reason := range []errtrace.Reason{
		"identity_avatar_token_invalid", "identity_avatar_origin_invalid", "identity_avatar_db_unavailable",
		"identity_avatar_not_bound", "identity_avatar_binding_invalid",
	} {
		ctx := errtrace.Begin(t.Context())
		errtrace.RecordFailure(ctx, reason+":synthetic-secret", errtrace.Detail{})
		errtrace.RecordFailure(ctx, reason, errtrace.Detail{})
		if errtrace.FirstReason(ctx) != reason {
			t.Fatal("头像失败原因未正确筛选")
		}
	}
}
