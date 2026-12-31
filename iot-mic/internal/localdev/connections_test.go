//go:build integration

package localdev_test

import (
	"context"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/redis/go-redis/v9"
)

// TestLocalConnections 仅显式联调时只读验证真实开发库与 Redis，不打印底层错误或凭据。
func TestLocalConnections(t *testing.T) {
	t.Chdir("../..")
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("本地数据库配置不可用")
	}
	defer db.Close()
	// 同时占用两个物理连接，避免只在池中的首个连接设置时区。
	for range 2 {
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatal("无法获取开发库连接")
		}
		defer conn.Close()
		var database, zone, date string
		const query = `SELECT current_database(), current_setting('TimeZone'),
			to_char(timestamptz '2026-12-31 16:00:00+00', 'YYYY-MM-DD')`
		if err := conn.QueryRowContext(ctx, query).Scan(&database, &zone, &date); err != nil || database != "iot_szld_v2" {
			t.Fatal("未连接预期 V2 库")
		}
		if zone != "Asia/Shanghai" || date != "2027-01-01" {
			t.Fatalf("开发库会话未按北京时间跨日，时区 %s", zone)
		}
	}
	password, err := localdev.RedisPassword()
	if err != nil {
		t.Fatal("本地 Redis 配置不可用")
	}
	client := redis.NewClient(&redis.Options{Addr: localdev.RedisAddress(), Password: password})
	defer client.Close()
	if pong, err := client.Ping(ctx).Result(); err != nil || pong != "PONG" {
		t.Fatal("本地 Redis 认证失败")
	}
}
