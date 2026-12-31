package svc

import (
	"database/sql"
	"testing"
)

// TestPlatformTransactionBoundary 缺少平台连接时不能调用业务写入。
func TestPlatformTransactionBoundary(t *testing.T) {
	// 连接不可用时不接受未开始事务的写入。
	err := WithTx(t.Context(), &ServiceContext{}, false, func(*sql.Tx) error { t.Fatal("未开启事务"); return nil })
	if err == nil {
		t.Fatal("缺库仍成功")
	}
}
