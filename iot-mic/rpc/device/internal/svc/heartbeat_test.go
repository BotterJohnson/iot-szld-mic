package svc

import (
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"strconv"
	"testing"
	"time"
)

// TestHeartbeatWindow 验证 Redis 窗口按实际心跳时间过期，旧事件与迟到写入不能延长窗口。
func TestHeartbeatWindow(t *testing.T) {
	server := miniredis.RunT(t)
	cache := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	defer cache.Close()
	now := time.Now().Truncate(time.Millisecond)
	ctx := t.Context()
	const key = "device:heartbeat:-7"
	if err := cacheHeartbeat(ctx, cache, -7, now.Add(-time.Minute), now); err != nil || server.Exists(key) {
		t.Fatal("过期心跳不能被缓存")
	}
	latest := now.Add(-20 * time.Second)
	if err := cacheHeartbeat(ctx, cache, -7, latest, now); err != nil {
		t.Fatal("缓存不能写入")
	}
	if err := cacheHeartbeat(ctx, cache, -7, latest.Add(-time.Microsecond), now); err != nil {
		t.Fatal("乱序写入失败")
	}
	if v, err := server.Get(key); err != nil || v != strconv.FormatInt(latest.UnixMicro(), 10) || server.TTL(key) != 40*time.Second {
		t.Fatal("乱序心跳覆盖了窗口")
	}
	server.FastForward(40 * time.Second)
	if server.Exists(key) {
		t.Fatal("心跳窗口未到期")
	}
}
