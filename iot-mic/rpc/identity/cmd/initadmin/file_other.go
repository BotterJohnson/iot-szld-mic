//go:build !windows

package main

import "os"

// createPrivateFile 只允许当前用户读写，不覆盖已有文件。
func createPrivateFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}
