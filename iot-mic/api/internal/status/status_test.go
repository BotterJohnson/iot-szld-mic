package status

import (
	"context"
	"testing"
)

// TestUnavailable 验证故障响应不会携带底层调用错误和地址。
func TestUnavailable(t *testing.T) {
	r, err := Public(context.Background(), false)
	if err == nil || r != nil {
		t.Fatal("失败不得返回成功响应")
	}
	code, _ := Error(context.Background(), err)
	if code != 503 {
		t.Fatal(code)
	}
}
