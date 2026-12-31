package avatarkey

import "testing"

// TestValid 仅接受目标端和目标账号对应的规范头像键。
func TestValid(t *testing.T) {
	const suffix = "abcdef1234567890abcdef1234567890"
	const key = "avatars/mini/42/" + suffix
	if !Valid("mini", 42, key) || !Valid("web", 42, "avatars/web/42/"+suffix) ||
		!Valid("web", -42, "avatars/web/-42/"+suffix) || !Valid("mini", 0, "avatars/mini/0/"+suffix) {
		t.Fatal("拒绝了合法头像键")
	}
	if Valid("mini", 43, key) || Valid("web", 42, key) ||
		Valid("other", 42, "avatars/other/42/"+suffix) || Valid("mini", 0, "avatars/mini/-0/"+suffix) {
		t.Fatal("允许跨账号、跨端或无效目标")
	}
	for _, invalid := range []string{"", key + "?signature", key[:len(key)-1], key + "0", "avatars/mini/042/" + suffix,
		"avatars/mini/42/../" + suffix, "avatars/mini/42/A" + suffix[1:], "avatars/mini/42/g" + suffix[1:]} {
		if Valid("mini", 42, invalid) {
			t.Fatal("非规范对象键通过检查")
		}
	}
}
