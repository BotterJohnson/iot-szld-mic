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

// TestDraftIdentity 在连接数据库前拒绝缺失请求或主体，纯预览仍需鉴权。
func TestDraftIdentity(t *testing.T) {
	ctx := t.Context()
	s := &svc.ServiceContext{}
	d := NewCreateRhythmDraftLogic(ctx, s)
	if _, err := d.CreateRhythmDraft(nil); status.Code(err) != codes.InvalidArgument {
		t.Fatal("未拒绝空请求")
	}
	if _, err := d.CreateRhythmDraft(&pb.RhythmDraftCreate{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("未拒绝无主体写入")
	}
	if _, err := d.CreateRhythmDraft(&pb.RhythmDraftCreate{ActorId: 1}); status.Code(err) != codes.Unavailable {
		t.Fatal("连接不可用时不得写入")
	}
	preview := NewPreviewRhythmLevelLogic(ctx, s)
	if _, err := preview.PreviewRhythmLevel(&pb.RhythmLevelPreview{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("预览必须有主体")
	}
	out, err := preview.PreviewRhythmLevel(&pb.RhythmLevelPreview{ActorId: 1})
	if err != nil || out.Valid || len(out.Issues) == 0 {
		t.Fatal("预览应给出可定位的错误")
	}
}

// TestDraftStorageErrors 保留业务错误码，数据库冲突、空记录和其他故障只返回固定提示。
func TestDraftStorageErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code codes.Code
	}{
		{sql.ErrNoRows, codes.NotFound},
		{errors.New("SECRET"), codes.Unavailable},
		{&pgconn.PgError{Code: "23505", Message: "SECRET"}, codes.AlreadyExists},
		{&pgconn.PgError{Code: "23514", Message: "SECRET"}, codes.FailedPrecondition},
		{status.Error(codes.FailedPrecondition, "分类已冻结"), codes.FailedPrecondition},
	} {
		e := draftError(tc.err)
		if status.Code(e) != tc.code || strings.Contains(e.Error(), "SECRET") {
			t.Fatal("错误码或脱敏错误")
		}
	}
}
