package localdev_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

// TestFilerAddress 仅容器默认直连 Filer，宿主必须明确配置可达的私有地址。
func TestFilerAddress(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "")
	t.Setenv("IOT_FILER_URL", "")
	if localdev.FilerAddress() != "" {
		t.Fatal("未配置的宿主不能猜测端口")
	}
	t.Setenv("IOT_FILER_URL", "https://10.0.0.7:8443/")
	if localdev.FilerAddress() != "https://10.0.0.7:8443" {
		t.Fatal("未按配置选择私有 Filer 地址")
	}
	t.Setenv("IOT_DOCKER_DEV", "1")
	for _, raw := range []string{"http://example.test", "https://192.0.2.1", "http://u:p@10.0.0.1", "http://seaweedfs:8888/buckets", "http://localhost:8888?test=1"} {
		t.Setenv("IOT_FILER_URL", raw)
		if localdev.FilerAddress() != "" {
			t.Fatal("无效 Filer 地址不应启用存储或回退默认地址")
		}
	}
}

// TestAvatarBucketName 保留本地配置读取边界，桶名只能是单个路径段。
func TestAvatarBucketName(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "")
	t.Setenv("S3_BUCKET", "untrusted")
	if name, err := localdev.AvatarBucketName(); err == nil || name != "" {
		t.Fatal("宿主缺少本地配置时不应使用环境中的桶名")
	}
	t.Setenv("IOT_DOCKER_DEV", "1")
	for _, name := range []string{"", ".", "..", "../other", "bad%2Fname", "bad?key", "bad#fragment", "bad\\key"} {
		t.Setenv("S3_BUCKET", name)
		if bucket, err := localdev.AvatarBucketName(); err == nil || bucket != "" {
			t.Fatal("拒绝非法桶名")
		}
	}
}
