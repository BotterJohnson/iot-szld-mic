package main

import (
	"path/filepath"
	"testing"
)

// TestCredentialFile 验证独占创建、凭据归属、读取与防覆盖；样本仅在 Go 测试目录中使用。
func TestCredentialFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	want := credential{UserID: 1234, Username: "m3_admin", Password: "example-only-not-a-real-password"}
	if got, err := LoadCredential(path); err != nil || got != nil {
		t.Fatal("文件缺失应允许首次初始化")
	}
	if err := SaveCredential(path, want); err != nil {
		t.Fatal("写入失败")
	}
	if err := SaveCredential(path, credential{}); err == nil {
		t.Fatal("不得覆盖已有凭据")
	}
	if got, err := LoadCredential(path); err != nil || got == nil || *got != want {
		t.Fatal("文件回读与原凭据不符")
	}
}
