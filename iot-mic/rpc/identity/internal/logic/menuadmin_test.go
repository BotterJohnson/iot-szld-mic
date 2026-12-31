package logic

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// TestMenuRoute 页面只能指向站内路由，目录不允许伪装为链接。
func TestMenuRoute(t *testing.T) {
	for _, path := range []string{"", "javascript:alert(1)", "//other.test", "/\\other.test", "/../path", "/%2f/other.test", "/x\n"} {
		if status.Code(validateMenuFields("page", "页面", path, "")) != codes.InvalidArgument {
			t.Errorf("非法路由 %q 未拒绝", path)
		}
	}
	if validateMenuFields("page", "页面", "/account/login-records", "") != nil || validateMenuFields("directory", "目录", "", "") != nil {
		t.Fatal("拒绝了合法菜单")
	}
	if validateMenuFields("directory", "目录", "/link", "") == nil || validateMenuFields("page", " ", "/page", "") == nil {
		t.Fatal("目录路由或空标题未拒绝")
	}
}
