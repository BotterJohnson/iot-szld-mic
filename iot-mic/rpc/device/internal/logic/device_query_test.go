package logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestDeviceQueryError 用虚构错误核对状态分类，任何分支都不得透传数据库原文。
func TestDeviceQueryError(t *testing.T) {
	for _, tc := range []struct {
		cause error
		code  codes.Code
	}{
		{sql.ErrNoRows, codes.NotFound},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{context.Canceled, codes.Canceled},
		{errors.New("db"), codes.Unavailable},
	} {
		err := deviceQueryError(fmt.Errorf("SECRET: %w", tc.cause))
		if status.Code(err) != tc.code || strings.Contains(err.Error(), "SECRET") {
			t.Fatalf("设备查询应返回脱敏状态 %v", tc.code)
		}
	}
}
