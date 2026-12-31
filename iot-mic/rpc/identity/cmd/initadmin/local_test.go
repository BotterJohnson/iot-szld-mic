package main

import (
	"testing"
)

// TestNoLocalDatabaseConfig 从没有项目配置的目录执行首管流程，应在写库前拒绝。
func TestNoLocalDatabaseConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	// 每次提供独立的密码缓冲区，模拟两次正确输入。
	read := func() ([]byte, error) {
		return []byte("test-no-database-123"), nil
	}
	if err := Run(t.Context(), []string{"-username", "new_admin"}, read, saveLocalAccounts); err == nil {
		t.Fatal("无项目配置不得初始化")
	}
}
