package logic

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestReleaseError 确认数据库异常只保留稳定状态，约束详情和连接信息不会透传。
func TestReleaseError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{sql.ErrNoRows, codes.NotFound},
		{&pgconn.PgError{Code: "23514", Message: "SECRET_CONSTRAINT"}, codes.FailedPrecondition},
		{errors.New("SECRET_CONNECTION"), codes.Unavailable},
	} {
		if err := releaseError(tc.err); status.Code(err) != tc.want || strings.Contains(err.Error(), "SECRET_") {
			t.Fatal("数据库错误未正确分类或包含敏感原文")
		}
	}
}

// TestReleaseBoundary 验证未授权、漏传主键和合法历史零主键在访问数据库前分别处理。
func TestReleaseBoundary(t *testing.T) {
	ctx := t.Context()
	sc := &svc.ServiceContext{}
	l := NewPublishRhythmReleaseLogic(ctx, sc)
	if _, err := l.PublishRhythmRelease(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("无会话不能发布")
	}
	req := &pb.RhythmReleaseTarget{ActorId: 3}
	if _, err := l.PublishRhythmRelease(req); status.Code(err) != codes.InvalidArgument {
		t.Fatal("缺少路径主键")
	}
	var id int64
	req.Id = &id
	if _, err := l.PublishRhythmRelease(req); status.Code(err) != codes.Unavailable {
		t.Fatal("零主键不应冒充缺省或因依赖缺失而放行")
	}
	if _, err := NewRollbackRhythmReleaseLogic(ctx, sc).RollbackRhythmRelease(&pb.RhythmRollbackTarget{Id: &id, ActorId: 3, DisableId: &id}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("禁止同时停用回退目标")
	}
	if _, err := NewSelectRhythmReleaseLogic(ctx, sc).SelectRhythmRelease(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("未授权不能读取目录")
	}
}
