package password_test

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
)

// TestPasswordLogin 验证相同口令独立加盐，可正确登录，且不忽略口令两端空格。
func TestPasswordLogin(t *testing.T) {
	const plain = " 仅用于登录测试 123 "
	first, err := password.Hash(plain)
	if err != nil {
		t.Fatal(err)
	}
	second, err := password.Hash(plain)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || strings.Contains(first, plain) || !strings.HasPrefix(first, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatal("密码摘要未独立加盐或格式错误")
	}
	if !password.Verify(first, plain) || password.Verify(first, strings.TrimSpace(plain)) {
		t.Fatal("密码必须逐字匹配")
	}
}

// TestUnusablePassword 保证空口令不能写入，未知账号及摘要缺失、参数损坏时拒绝登录。
func TestUnusablePassword(t *testing.T) {
	if _, err := password.Hash(""); err == nil {
		t.Error("不能创建空口令摘要")
	}
	const plain = "仅用于异常摘要校验 123"
	hash, err := password.Hash(plain)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"", hash[:len(hash)-1], strings.Replace(hash, "m=65536", "m=65537", 1), hash[:len(hash)-1] + "!"} {
		if password.Verify(invalid, plain) {
			t.Fatal("无效摘要不应通过登录")
		}
	}
}
