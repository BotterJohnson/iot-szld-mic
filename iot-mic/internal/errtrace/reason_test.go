package errtrace_test

import (
	"context"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
)

// TestFailureScope 首个白名单原因生效；非法格式不记录，嵌套审计不影响原业务。
func TestFailureScope(t *testing.T) {
	ctx := errtrace.Begin(context.Background())
	errtrace.RecordFailure(ctx, "SECRET_REASON", errtrace.Detail{ContentBytes: 99})
	errtrace.RecordFailure(ctx, errtrace.RPCUnavailable, errtrace.Detail{Format: "SECRET_FORMAT", ContentBytes: 33})
	errtrace.RecordFailure(ctx, errtrace.RPCTimeout, errtrace.Detail{Format: "png", ContentBytes: 42})
	audit := errtrace.Begin(ctx)
	errtrace.RecordFailure(audit, errtrace.RPCTimeout, errtrace.Detail{Format: "png", ContentBytes: 42})
	if errtrace.FirstReason(ctx) != errtrace.RPCUnavailable || errtrace.FirstDetail(ctx) != (errtrace.Detail{ContentBytes: 33}) || errtrace.FirstMethod(ctx) != "" {
		t.Fatal("原始原因不可信或被后续错误覆盖")
	}
	if errtrace.FirstReason(audit) != errtrace.RPCTimeout || errtrace.FirstDetail(audit).Format != "png" {
		t.Fatal("审计未独立追踪")
	}
}
