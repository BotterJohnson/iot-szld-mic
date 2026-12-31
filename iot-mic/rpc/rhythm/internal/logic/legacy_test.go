package logic

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLegacyBoundary 在访问存储前检查主体、必传值、十进制主键和协议原值。
func TestLegacyBoundary(t *testing.T) {
	ctx := t.Context()
	s := &svc.ServiceContext{}
	l := NewCreateLegacyModeLogic(ctx, s)
	on := true
	zero, one, negative := int32(0), int32(1), int32(-1)
	valid := &pb.LegacyNewMode{Code: "001", Name: "测试模式", SortOrder: &zero, Enabled: &on, Rate: &zero, ProtocolValue: &zero, DurationMinutes: &one}
	if _, err := l.CreateLegacyMode(valid); status.Code(err) != codes.PermissionDenied {
		t.Fatal("缺失操作人不得创建模式")
	}
	valid.ActorId = 1
	if _, err := l.CreateLegacyMode(valid); status.Code(err) != codes.Unavailable {
		t.Fatal("显式零值应通过校验，在缺失存储时返回不可用")
	}
	for _, v := range []*int32{nil, &zero, &negative} {
		valid.DurationMinutes = v
		if _, err := l.CreateLegacyMode(valid); status.Code(err) != codes.InvalidArgument {
			t.Fatal("持续分钟数须为正")
		}
	}
	valid.DurationMinutes = &one
	valid.Icon = "https://invalid.test/secret"
	if _, err := l.CreateLegacyMode(valid); status.Code(err) != codes.InvalidArgument {
		t.Fatal("禁止写入临时文件地址")
	}
	valid.Icon = ""
	valid.Rate = nil
	if _, err := l.CreateLegacyMode(valid); status.Code(err) != codes.InvalidArgument {
		t.Fatal("缺省频率不得当作零")
	}
	save := NewUpdateLegacyPrescriptionLogic(ctx, s)
	req := &pb.LegacyEditRx{ActorId: 1, Name: "处方", SortOrder: &zero, Enabled: &on, ProtocolValue: &one, Rate: &zero, DurationMinutes: &one}
	id := int64(0)
	req.Id = &id
	if _, err := save.UpdateLegacyPrescription(req); status.Code(err) != codes.InvalidArgument {
		t.Fatal("未传分组须拒绝")
	}
	req.GroupId = &id
	if _, err := save.UpdateLegacyPrescription(req); status.Code(err) != codes.Unavailable {
		t.Fatal("零值历史分组主键应允许")
	}
	req.Id = nil
	if _, err := save.UpdateLegacyPrescription(req); status.Code(err) != codes.InvalidArgument {
		t.Fatal("不可把未传更新主键当作历史零值")
	}
	if _, err := NewListPrescriptionGroupsLogic(ctx, s).ListPrescriptionGroups(&pb.LegacyPage{ActorId: 1, Page: 1, PageSize: 101}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("查询上限无效")
	}
}

// TestLegacyError 隔离数据库错误，避免把素材、名称或数据库内部信息返回到网关。
func TestLegacyError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{&pgconn.PgError{Code: "23505", Message: "SECRET_DB"}, codes.AlreadyExists},
		{sql.ErrNoRows, codes.NotFound}, {context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("SECRET_DB"), codes.Unavailable},
	} {
		err := legacyError(tc.err)
		if status.Code(err) != tc.want || status.Convert(err).Message() == "SECRET_DB" {
			t.Fatal("错误分类或脱敏错误")
		}
	}
}

// TestLegacyMedia 历史素材仅回传标准十进制文件主键，忽略临时链接和对象存储路径。
func TestLegacyMedia(t *testing.T) {
	for _, raw := range []string{"0", "-42", "9007199254740993"} {
		if legacyMedia(raw) != raw {
			t.Fatal("标准文件主键被过滤")
		}
	}
	for _, raw := range []string{"", "001", "+42", "9223372036854775808", "files/test.png", "https://invalid.test/secret"} {
		if legacyMedia(raw) != "" {
			t.Fatal("泄漏无效文件引用")
		}
	}
}
