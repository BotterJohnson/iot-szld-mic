package main

import (
	"context"
	"testing"
)

// TestFirstAdminRequiresExplicitPassword 首管必须明确指定登录名并两次输入同一合规口令，校验失败时不得写库。
func TestFirstAdminRequiresExplicitPassword(t *testing.T) {
	// 每项描述一组应在写库前被拒绝的参数和终端输入。
	for _, tc := range []struct {
		args            []string
		secret, confirm string
	}{
		{nil, "", ""},
		{[]string{"-username", " user "}, "", ""},
		{[]string{"-username", "user", "-dev"}, "", ""},
		{[]string{"-username", "user"}, "short", "short"},
		{[]string{"-username", "user"}, "secret-test-1", "secret-test-2"},
	} {
		prompts := []string{tc.secret, tc.confirm}
		// 模拟终端密码输入，不连接真实终端。
		read := func() ([]byte, error) {
			s := prompts[0]
			prompts = prompts[1:]
			return []byte(s), nil
		}
		// 任何写入都表示未在命令入口拦截错误输入。
		reject := func(context.Context, []account, func() error) error {
			t.Fatal("非法参数进入了初始化事务")
			return nil
		}
		if Run(t.Context(), tc.args, read, reject) == nil {
			t.Fatal("未拒绝错误参数或无效口令")
		}
	}
}
