//go:build !windows

package main

import "os"

// createPrivateFile 非 Windows 环境按当前用户独占读写模式创建凭据。
func createPrivateFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}

// isPrivate 拒绝复用对组或其他用户开放的凭据。
func isPrivate(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode().Perm() == 0600
}
