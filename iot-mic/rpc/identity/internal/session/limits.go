package session

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// 登录仅累计密码校验失败。
	accountLimit = 5
	sourceLimit  = 30
	// 注册在放行时即计次，与后续业务结果无关。
	registrationAccountLimit = 3
	registrationSourceLimit  = 10
	// 每个账号、来源及业务分别从首次计次起算窗口。
	attemptWindow = 15 * time.Minute
)

// ErrLimited 表示账号或可信来源已用完本次窗口的尝试次数。
var ErrLimited = errors.New("尝试次数过多")

// 原子检查两种限额，均有余额才一起计次，后续尝试不延长窗口。
var attemptLimit = redis.NewScript(`
for i = 1, 2 do
    if tonumber(redis.call("GET", KEYS[i]) or "0") >= tonumber(ARGV[i]) then
        return 1
    end
end
if ARGV[4] == "1" then
    for i = 1, 2 do
        if redis.call("INCR", KEYS[i]) == 1 then
            redis.call("PEXPIRE", KEYS[i], ARGV[3])
        end
    end
end
return 0
`)

// CheckLogin 在校验密码前检查规范化账号及网关确认的来源地址。
func (s *Store) CheckLogin(ctx context.Context, account, source string) error {
	return s.limit(ctx, account, source, false)
}

// FailLogin 只记录凭据校验失败，达到阈值后的请求直接拒绝。
func (s *Store) FailLogin(ctx context.Context, account, source string) error {
	return s.limit(ctx, account, source, true)
}

// limit 沿用登录失败的键名，保留已有窗口内的计数。
func (s *Store) limit(ctx context.Context, account, source string, record bool) error {
	keys := []string{key("account", account), key("source", source)}
	return s.applyLimit(ctx, keys, accountLimit, sourceLimit, record)
}

// CheckRegistration 原子检查并记录本次注册尝试，使用独立于登录的账号和可信来源计数。
func (s *Store) CheckRegistration(ctx context.Context, account, source string) error {
	keys := []string{key("registration:account", account), key("registration:source", source)}
	return s.applyLimit(ctx, keys, registrationAccountLimit, registrationSourceLimit, true)
}

// applyLimit 按账号、来源顺序传入两组限额，Redis 故障时返回原始错误。
func (s *Store) applyLimit(ctx context.Context, keys []string, maxAccount, maxSource int, record bool) error {
	blocked, err := attemptLimit.Run(ctx, s.client, keys, maxAccount, maxSource, attemptWindow.Milliseconds(), record).Int64()
	if err != nil {
		return err
	}
	if blocked != 0 {
		return ErrLimited
	}
	return nil
}

// ClearFailures 登录成功只清理账号计数，防止同一来源使用有效账号反复重置额度。
func (s *Store) ClearFailures(ctx context.Context, account string) error {
	return s.client.Del(ctx, key("account", account)).Err()
}
