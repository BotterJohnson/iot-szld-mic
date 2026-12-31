package svc

import (
	"context"
	"database/sql"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/redis/go-redis/v9"
)

// WebUsers 是身份服务读取 Web 账号及实时授权的数据库边界。
type WebUsers interface {
	// CreatePending 仅新增禁用且无授权的账号，重名返回未创建。
	CreatePending(ctx context.Context, username, hash string) (bool, error)
	// Credentials 只查询密码验证所需字段。
	Credentials(ctx context.Context, username string) (int64, string, error)
	// WithCurrentCredentials 仅在锁定账号且凭据依然有效时签发会话。
	WithCurrentCredentials(ctx context.Context, id int64, hash string, issue func() error) error
	// Profile 读取账号当前的完整授权。
	Profile(ctx context.Context, id int64) (*pb.Profile, error)
}

// IdentityVerifier 仅核实主体并返回绑定的本地账号，不能授予角色或签发会话。
type IdentityVerifier interface {
	// Verify 对凭据不符返回不可复核的结果，仅在核验服务故障时返回错误。
	Verify(ctx context.Context, username, secret string) (IdentityProof, error)
}

// IdentityProof 保留已知的本地账号供审计。只有身份已核实才提供签发前复查能力。
type IdentityProof struct {
	LocalUserID *int64
	// WithCurrent 在身份仍有效期间同步执行一次回调，禁止跨请求复用。
	WithCurrent func(issue func() error) error
}

// ServiceContext 持有身份服务共享的授权读取器和会话仓库。
type ServiceContext struct {
	Config   config.Config
	Users    WebUsers
	Verifier IdentityVerifier
	Sessions *session.Store
	DB       *sql.DB
	Cache    *redis.Client
}

// NewServiceContext 配置本地 V2 和 Redis 连接池，容器和本机复用同一套依赖。
func NewServiceContext(c config.Config) *ServiceContext {
	secret, err := localdev.RedisPassword()
	if err != nil {
		panic("身份服务缺少本地 Redis 配置")
	}
	db, err := localdev.OpenDB()
	if err != nil {
		panic("身份服务缺少本地数据库配置")
	}
	db.SetMaxOpenConns(12)
	cache := redis.NewClient(&redis.Options{
		Addr: localdev.RedisAddress(), Password: secret, MaxRetries: -1, DialTimeout: time.Second, ContextTimeoutEnabled: true,
	})
	return &ServiceContext{Config: c, Users: model.WebUsers{DB: db}, Sessions: session.New(cache), DB: db, Cache: cache}
}

// Close 在 RPC 服务停止之后释放连接池。
func (s *ServiceContext) Close() {
	s.Cache.Close()
	s.DB.Close()
}
