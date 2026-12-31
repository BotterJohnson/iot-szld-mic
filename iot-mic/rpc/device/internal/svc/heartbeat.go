package svc

import (
	"context"
	"strconv"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

// heartbeatCache 复用开发 Redis，仅保存短期心跳证据。缓存异常不阻止设备快照落库。
func heartbeatCache() *redis.Client {
	secret, err := localdev.RedisPassword()
	if err != nil {
		return nil
	}
	return redis.NewClient(&redis.Options{Addr: localdev.RedisAddress(), Password: secret, MaxRetries: -1, DialTimeout: 80 * time.Millisecond, ContextTimeoutEnabled: true})
}

// 心跳提交与写入缓存的次序可能不同，原子比较时间后才更新剩余有效期。
var advanceHeartbeat = redis.NewScript(`
local previous = redis.call("get", KEYS[1])
if previous and tonumber(previous) >= tonumber(ARGV[1]) then return 0 end
redis.call("set", KEYS[1], ARGV[1], "PX", ARGV[2])
return 1`)

// cacheHeartbeat 使用稳定设备主键，保留同毫秒内的顺序，不为延迟上报续满一分钟。
func cacheHeartbeat(ctx context.Context, client *redis.Client, id int64, at, now time.Time) error {
	ttl := min(model.OnlineWindow, at.Add(model.OnlineWindow).Sub(now)).Milliseconds()
	if ttl <= 0 || client == nil {
		return nil
	}
	key := "device:heartbeat:" + strconv.FormatInt(id, 10)
	return advanceHeartbeat.Run(ctx, client, []string{key}, at.UnixMicro(), ttl).Err()
}

// PublishHeartbeat 只在真实心跳已提交后更新可重建窗口，不让缓存故障引起上游重发。
func (s *ServiceContext) PublishHeartbeat(ctx context.Context, id int64, at time.Time) {
	child, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := cacheHeartbeat(child, s.cache, id, at, time.Now()); err != nil {
		logx.WithContext(ctx).Error("设备心跳缓存更新失败，已保留数据库证据")
	}
}
