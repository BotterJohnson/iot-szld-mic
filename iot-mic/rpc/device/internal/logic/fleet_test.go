package logic

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestFleetRPCBoundary 验证空请求、缺失主体和缺失数据库依次在进入业务前被拒绝。
func TestFleetRPCBoundary(t *testing.T) {
	l := NewCreateFleetDeviceLogic(t.Context(), nil)
	if reply, err := l.CreateFleetDevice(nil); reply != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatal("空请求未归类为参数错误")
	}
	req := &pb.FleetCreateRequest{}
	if reply, err := l.CreateFleetDevice(req); reply != nil || status.Code(err) != codes.PermissionDenied {
		t.Fatal("未认证主体被放行")
	}
	req.Access = &pb.DeviceAccess{ActorId: 1}
	if reply, err := l.CreateFleetDevice(req); reply != nil || status.Code(err) != codes.Unavailable {
		t.Fatal("数据库不可用未返回服务异常")
	}
}

// TestFleetRPCError 验证数据库和业务错误按类别返回，不透传下游附带的信息。
func TestFleetRPCError(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{errors.New("SECRET_SQL"), codes.Unavailable},
		{sql.ErrNoRows, codes.NotFound},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{context.Canceled, codes.Canceled},
		{status.Error(codes.PermissionDenied, "SECRET_ROLE"), codes.PermissionDenied},
		{status.Error(codes.InvalidArgument, "SECRET_VALUES"), codes.InvalidArgument},
		{&pgconn.PgError{Code: "23505", Message: "SECRET_ID"}, codes.AlreadyExists},
		{&pgconn.PgError{Code: "23503", Message: "SECRET_COLUMN"}, codes.FailedPrecondition},
		{&pgconn.PgError{Code: "23514", Message: "SECRET_COLUMN"}, codes.InvalidArgument},
	} {
		got := fleetRPCError(tt.err)
		if status.Code(got) != tt.want || strings.Contains(got.Error(), "SECRET") {
			t.Fatalf("RPC 错误类别错误或泄漏细节，期望 %s", tt.want)
		}
	}
}
