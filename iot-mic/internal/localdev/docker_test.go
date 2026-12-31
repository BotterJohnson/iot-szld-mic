package localdev_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/zeromicro/go-zero/zrpc"
)

// TestDockerRPC 只在显式容器开发模式改写监听地址，端口、原生开发和生产配置保持不变。
func TestDockerRPC(t *testing.T) {
	for _, tc := range []struct{ flag, mode, host string }{
		{"", "dev", "127.0.0.1"}, {"1", "pro", "127.0.0.1"}, {"1", "dev", "0.0.0.0"},
	} {
		t.Setenv("IOT_DOCKER_DEV", tc.flag)
		var c zrpc.RpcServerConf
		c.Mode, c.ListenOn = tc.mode, "127.0.0.1:18103"
		c.DevServer.Host, c.DevServer.Port = "127.0.0.1", 19103
		localdev.ConfigureRPC(&c)
		if c.ListenOn != tc.host+":18103" || c.DevServer.Host != tc.host || c.DevServer.Port != 19103 {
			t.Fatal("RPC 或指标监听地址不符")
		}
	}
}

// TestDockerCredentials 仅使用注入给当前进程的虚构凭据，不拨号、不输出配置。
func TestDockerCredentials(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "")
	if localdev.RedisAddress() != "127.0.0.1:16379" {
		t.Fatal("默认开发地址被修改")
	}
	t.Setenv("IOT_DOCKER_DEV", "1")
	t.Setenv("POSTGRES_USER", "test")
	t.Setenv("POSTGRES_PASSWORD", "test@=#")
	t.Setenv("POSTGRES_DB", "ignored")
	t.Setenv("REDIS_PASSWORD", "test-cache")
	t.Setenv("S3_BUCKET", "test-bucket")
	t.Setenv("IOT_FILER_URL", "")
	if localdev.RedisAddress() != "redis:6379" || localdev.FilerAddress() != "http://seaweedfs:8888" {
		t.Fatal("依赖服务未切换到容器网络")
	}
	if pass, err := localdev.RedisPassword(); err != nil || pass != "test-cache" {
		t.Fatal("Redis 配置读取失败")
	}
	if bucket, err := localdev.AvatarBucketName(); err != nil || bucket != "test-bucket" {
		t.Fatal("原桶名配置读取失败")
	}
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("容器数据库配置读取失败")
	}
	db.Close()
}
