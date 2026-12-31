package avatarkey

import (
	"strings"
	"testing"
)

// TestPublicURL 只接受规范随机令牌，地址完全取自受控来源，拒绝将键、参数或完整链接当作令牌。
func TestPublicURL(t *testing.T) {
	t.Setenv("IOT_AVATAR_PUBLIC_URL", "https://images.example.invalid")
	token := strings.Repeat("1234abcd", 8)
	got, err := PublicURL(token)
	if err != nil || got != "https://images.example.invalid/media/avatars/"+token {
		t.Fatal("公开头像地址格式不符")
	}
	if parsed, err := Token(got); err != nil || parsed != token {
		t.Fatal("规范的公开地址应能还原令牌")
	}
	for _, bad := range []string{got + "?q=x", got + "#x", strings.Replace(got, "images.", "foreign.", 1), strings.Replace(got, "/media/", "/other/", 1)} {
		if parsed, err := Token(bad); err == nil || parsed != "" {
			t.Fatal("拒绝来源、路径或附加字段未经核验的地址")
		}
	}
	for _, bad := range []string{"", token[:63], strings.ToUpper(token), token + "a", "../" + token, token + "?test", got, New("web", 1)} {
		if address, err := PublicURL(bad); err == nil || address != "" || ValidToken(bad) {
			t.Fatal("非法令牌生成了公开地址")
		}
	}
	t.Setenv("IOT_AVATAR_PUBLIC_URL", "https://user:secret@example.invalid")
	if address, err := PublicURL(token); err == nil || address != "" {
		t.Fatal("不应接受携带凭据的公开地址")
	}
}
