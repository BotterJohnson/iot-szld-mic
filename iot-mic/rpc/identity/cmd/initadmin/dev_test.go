package main

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
)

// TestDevCredentials 验证开发模式按限定角色建号，只在提交前写出对应的随机口令且不会覆盖已有文件。
func TestDevCredentials(t *testing.T) {
	work := t.TempDir() + "/work"
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	const file = "../.local/m2-accounts.json"
	var staged []account
	// 模拟事务边界，只在所有用户预备成功后调用凭据写入。
	save := func(_ context.Context, users []account, beforeCommit func() error) error {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatal("事务开始前不应写出凭据")
		}
		staged = users
		if err := beforeCommit(); err != nil {
			return err
		}
		if beforeCommit() == nil {
			t.Fatal("重复写入应拒绝覆盖已有密码文件")
		}
		return nil
	}
	if err := Run(t.Context(), []string{"-dev"}, nil, save); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// 从开发凭据文件核对账号归属及密码。
	var creds []struct{ Username, Password, UserID string }
	if err := json.Unmarshal(data, &creds); err != nil || len(creds) != 4 || len(staged) != 4 {
		t.Fatal("开发凭据结构或数量不符")
	}
	seen := make(map[string]bool)
	for i, name := range []string{"m2_admin", "m2_user", "m2_restricted", "m2_disabled"} {
		u, c := staged[i], creds[i]
		if u.username != name || c.Username != name || c.UserID != strconv.FormatInt(u.id, 10) || len(c.Password) < 12 ||
			seen[c.Password] || !password.Verify(u.hash, c.Password) {
			t.Fatal("开发凭据未与各自账号独立匹配")
		}
		seen[c.Password] = true
		if u.enabled != (i < 3) || u.pages != (i < 2) || u.group != (i == 1) || u.source != (i == 0) {
			t.Fatal("用户启停状态、组授权或权限范围错误")
		}
	}
}
