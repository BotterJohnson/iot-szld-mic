package logic

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAdminAccessFailsClosed 缺少数据库时拒绝访问，错误类型与对外消息不能泄漏下游细节。
func TestAdminAccessFailsClosed(t *testing.T) {
	if err := adminRead(t.Context(), &svc.ServiceContext{}, 0, "user.read", "web"); status.Code(err) != codes.Unavailable {
		t.Fatal("未拒绝缺失的权限查询入口")
	}
	// 写入依赖不可用时不能进入修改回调。
	err := adminWrite(t.Context(), &svc.ServiceContext{}, 0, "user.create", "web", func(*sql.Tx) error {
		t.Fatal("未核权就写入")
		return nil
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatal("写服务缺失需明确返回不可用")
	}
	// 错误与对外状态码的对应样例。
	for _, sample := range []struct {
		err  error
		want codes.Code
	}{
		{sql.ErrNoRows, codes.NotFound}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("内部详情"), codes.Unavailable},
	} {
		out := adminError(sample.err)
		if status.Code(out) != sample.want || status.Convert(out).Message() == sample.err.Error() {
			t.Error("数据库错误映射错误")
		}
	}
}
