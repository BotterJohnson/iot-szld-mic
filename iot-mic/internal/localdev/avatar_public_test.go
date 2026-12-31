package localdev_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

// TestAvatarPublicURL 宿主和开发容器对浏览器均使用网关地址，保留非默认端口。
func TestAvatarPublicURL(t *testing.T) {
	for _, docker := range []string{"", "1"} {
		t.Setenv("IOT_DOCKER_DEV", docker)
		t.Setenv("IOT_AVATAR_PUBLIC_URL", "")
		u, err := localdev.AvatarPublicURL()
		if err != nil || u == nil || u.String() != "http://127.0.0.1:18080" {
			t.Fatal("浏览器默认地址不应随服务所在网络改变")
		}
		t.Setenv("IOT_AVATAR_PUBLIC_URL", "https://Images.Example.test:443/")
		u, err = localdev.AvatarPublicURL()
		if err != nil || u == nil || u.String() != "https://images.example.test" {
			t.Fatal("未规范化 HTTPS 域名、端口与根路径")
		}
		t.Setenv("IOT_AVATAR_PUBLIC_URL", "https://Images.Example.test:8443/")
		u, err = localdev.AvatarPublicURL()
		if err != nil || u == nil || u.String() != "https://images.example.test:8443" {
			t.Fatal("应保留自定义网关端口")
		}
	}
}

// TestAvatarPublicURLInvalid 显式网关源无效时拒绝构造，不回退或回显原值。
func TestAvatarPublicURLInvalid(t *testing.T) {
	for _, raw := range []string{
		"seaweedfs:8888", "http://seaweedfs:8888", "http://seaweedfs:8333", "ftp://images.test", "https://",
		"https://user:secret@images.test", "https://images.test/path", "https://images.test/?secret=1",
		"https://images.test?", "https://images.test/#secret", "http://:8333", "http://host:0", "http://host:65536",
	} {
		t.Setenv("IOT_AVATAR_PUBLIC_URL", raw)
		if u, err := localdev.AvatarPublicURL(); err == nil || u != nil {
			t.Fatal("接受了无效的公开地址")
		}
	}
}
