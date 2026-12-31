package localdev

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// OpenDB 固定连接同一 V2 开发库，忽略 Compose 用于首次建库的 POSTGRES_DB。
// 凭据用字段赋值，避免特殊字符改变连接目标或进入连接字符串及诊断信息。
func OpenDB() (*sql.DB, error) {
	user, err := credential("POSTGRES_USER")
	if err != nil {
		return nil, err
	}
	password, err := credential("POSTGRES_PASSWORD")
	if err != nil {
		return nil, err
	}
	endpoint := "host=127.0.0.1 port=15432"
	if Docker() {
		endpoint = "host=postgres port=5432"
	}
	cfg, err := pgx.ParseConfig(endpoint + " dbname=iot_szld_v2 sslmode=disable connect_timeout=4 user=localdev password=unused")
	if err != nil {
		return nil, errors.New("无法解析本地开发库配置")
	}
	cfg.User, cfg.Password = user, password
	// 每个新连接在握手时设置会话时区，按北京时间划分自然日，不改数据库全局配置和既有时刻。
	cfg.RuntimeParams["timezone"] = businessZone
	cfg.Fallbacks = nil
	return stdlib.OpenDB(*cfg), nil
}
