// Package session 管理 Web 登录凭据与失败次数，Redis 只接收凭据摘要。
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	sessionLifetime = 8 * time.Hour
	accessLifetime  = 15 * time.Minute
)

var ErrInvalid = errors.New("无效或已过期的会话")

// Tokens 包含会话所属用户、两种凭据及各自的绝对到期时间。
type Tokens struct {
	UserID                            int64
	AccessToken, SessionToken         string
	AccessExpiresAt, SessionExpiresAt time.Time
}

// Store 通过 Redis 管理独立登录会话和失败次数。
type Store struct{ client *redis.Client }

// New 复用服务进程已有的 Redis 连接池。
func New(client *redis.Client) *Store {
	return &Store{client: client}
}

// randomToken 生成独立的 256 位随机凭据，可直接用于 Cookie 或请求头。
func randomToken() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// key 按用途隔离键空间，令牌、账号和来源均不以原文进入 Redis。
func key(kind, value string) string {
	digest := sha256.Sum256([]byte(value))
	return "iot:identity:" + kind + ":" + base64.RawURLEncoding.EncodeToString(digest[:])
}

// 同一次原子操作写入两种凭据，并按 Redis 的实际过期时间返回毫秒时间戳。
var create = redis.NewScript(`
redis.call("SET", KEYS[1], ARGV[1], "PX", ARGV[2])
redis.call("SET", KEYS[2], KEYS[1], "PX", ARGV[3])
return {redis.call("PEXPIRETIME", KEYS[1]), redis.call("PEXPIRETIME", KEYS[2])}
`)

// Create 每次登录分配独立会话，同一用户的不同浏览器互不影响。
func (s *Store) Create(ctx context.Context, userID int64) (Tokens, error) {
	tokens := Tokens{UserID: userID, SessionToken: randomToken(), AccessToken: randomToken()}
	keys := []string{key("session", tokens.SessionToken), key("access", tokens.AccessToken)}
	expiry, err := create.Run(ctx, s.client, keys, userID, sessionLifetime.Milliseconds(), accessLifetime.Milliseconds()).Int64Slice()
	if err != nil {
		return Tokens{}, err
	}
	tokens.SessionExpiresAt = time.UnixMilli(expiry[0])
	tokens.AccessExpiresAt = time.UnixMilli(expiry[1])
	return tokens, nil
}

// 短令牌只存会话键。注销删除会话后，所有未过期的短令牌也立即失效。
var resolve = redis.NewScript(`
local session = redis.call("GET", KEYS[1])
if not session then return false end
return redis.call("GET", session)
`)

// Resolve 原子校验 Bearer 及会话，保留 Redis 故障供上层区别于无效凭据。
func (s *Store) Resolve(ctx context.Context, accessToken string) (int64, error) {
	id, err := resolve.Run(ctx, s.client, []string{key("access", accessToken)}).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, ErrInvalid
	}
	return id, err
}

// 读取剩余时间与签发在同一脚本内执行，退出后不会再生成有效的短令牌。
// 用户 ID 直接返回字符串，避免 Lua 浮点数损失 bigint 精度。
var restore = redis.NewScript(`
local ttl = redis.call("PTTL", KEYS[1])
if ttl <= 0 then return false end
redis.call("SET", KEYS[2], KEYS[1], "PX", math.min(ttl, tonumber(ARGV[1])))
return {redis.call("GET", KEYS[1]), redis.call("PEXPIRETIME", KEYS[1]), redis.call("PEXPIRETIME", KEYS[2])}
`)

// Restore 仅换发 Bearer，不延长或轮换多个标签页共用的 Cookie 会话。
func (s *Store) Restore(ctx context.Context, sessionToken string) (Tokens, error) {
	accessToken := randomToken()
	keys := []string{key("session", sessionToken), key("access", accessToken)}
	result, err := restore.Run(ctx, s.client, keys, accessLifetime.Milliseconds()).Int64Slice()
	if errors.Is(err, redis.Nil) {
		return Tokens{}, ErrInvalid
	}
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{UserID: result[0], SessionToken: sessionToken, AccessToken: accessToken,
		SessionExpiresAt: time.UnixMilli(result[1]), AccessExpiresAt: time.UnixMilli(result[2])}, nil
}

var ErrConflict = errors.New("两种凭据指向不同的有效会话")

// 原子校验凭据、取出审计用户并删除会话。冲突用独立文本标识，保留完整的 bigint 取值范围。
var logout = redis.NewScript(`
local bearer = redis.call("GET", KEYS[1])
local cookie = KEYS[2]
local uid = bearer and redis.call("GET", bearer)
local target = bearer
if not uid then
    target = cookie
    uid = redis.call("GET", cookie)
elseif bearer ~= cookie and redis.call("EXISTS", cookie) == 1 then
    return "conflict"
end
if not uid then return false end
redis.call("DEL", target)
return uid
`)

// Logout 允许任一有效凭据退出；若两者分别指向不同会话，即使同一用户也不代为选择。
func (s *Store) Logout(ctx context.Context, accessToken, sessionToken string) (int64, error) {
	keys := []string{key("access", accessToken), key("session", sessionToken)}
	result, err := logout.Run(ctx, s.client, keys).Text()
	if errors.Is(err, redis.Nil) {
		return 0, ErrInvalid
	}
	if err != nil {
		return 0, err
	}
	if result == "conflict" {
		return 0, ErrConflict
	}
	return strconv.ParseInt(result, 10, 64)
}

// 每批只删除用户 ID 字符串完全相同的会话，避免 Lua 浮点精度导致误删相邻账号。
var revokeBatch = redis.NewScript(`
for _, session in ipairs(KEYS) do
    if redis.call("GET", session) == ARGV[1] then
        redis.call("DEL", session)
    end
end
return 1
`)

// RevokeUser 由账号写事务持有用户行锁时调用，登录必须在同一行加共享锁才能签发新会话。
// M2 会话只有令牌摘要索引，分批删除原始记录可防止撤销标记被 Redis 淘汰后旧会话复活。
// 任一批失败都让上层回滚账号变更，已经撤销的会话不会恢复。
func (s *Store) RevokeUser(ctx context.Context, userID int64) error {
	var cursor uint64
	for {
		keys, next, err := s.client.Scan(ctx, cursor, "iot:identity:session:*", 256).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := revokeBatch.Run(ctx, s.client, keys, userID).Err(); err != nil {
				return err
			}
		}
		if next == 0 {
			return nil
		}
		cursor = next
	}
}
