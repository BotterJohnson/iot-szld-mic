package logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestCatalogError 分类目录存储错误，确保 SQL 细节、原始输入和内部故障信息不会穿透服务边界。
func TestCatalogError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{sql.ErrNoRows, codes.NotFound},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{context.Canceled, codes.Canceled},
		{model.ErrProductUnavailable, codes.FailedPrecondition},
		{&pgconn.PgError{Code: "23505", Detail: "SECRET_CODE"}, codes.AlreadyExists},
		{errors.New("SECRET_DB"), codes.Unavailable},
	} {
		err := catalogError(fmt.Errorf("SECRET_DATA: %w", tc.err))
		if status.Code(err) != tc.want || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("预期脱敏的目录错误 %s", tc.want)
		}
	}
}
