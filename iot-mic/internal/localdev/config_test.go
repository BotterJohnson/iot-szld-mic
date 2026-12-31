package localdev_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

// TestMissingLocalConfig 从包目录运行时不得搜索父目录、继承系统配置或暴露密码。
func TestMissingLocalConfig(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "")
	t.Setenv("REDIS_PASSWORD", "untrusted")
	if password, err := localdev.RedisPassword(); err == nil || password != "" {
		t.Fatal("缺少项目配置时应拒绝返回凭据")
	}
}

// TestOpenDBWithoutConfig 配置缺失时不能回退到系统默认库或凭据。
func TestOpenDBWithoutConfig(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "")
	if db, err := localdev.OpenDB(); err == nil || db != nil {
		t.Fatal("缺少项目配置时不应返回连接池")
	}
}
