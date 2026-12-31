package svc

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
)

// AuditDB 复用平台连接池与事务共有的方法，允许审计与头像联测回滚。
type AuditDB interface {
	// ExecContext 在请求期限内执行平台写入。
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	// QueryContext 在请求期限内读取平台记录。
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// ServiceContext 保存平台服务配置、数据库连接与本地私有桶。
type ServiceContext struct {
	Config  config.Config
	DB      AuditDB
	Avatars AvatarBucket
	Files   AvatarBucket
}

// NewServiceContext 私有桶配置异常只影响文件功能，保留审计与探活。
func NewServiceContext(c config.Config) *ServiceContext {
	db, err := localdev.OpenDB()
	if err != nil {
		logx.Error("平台数据库配置不可用")
		return &ServiceContext{Config: c}
	}
	sc := &ServiceContext{Config: c, DB: db}
	sc.Avatars, err = newAvatarBucket()
	if bucket, ok := sc.Avatars.(*avatarBucket); ok {
		files := *bucket
		files.deviceFiles = true
		sc.Files = &files
	}
	if err != nil {
		logx.Error("平台头像对象存储配置不可用")
	}
	return sc
}
