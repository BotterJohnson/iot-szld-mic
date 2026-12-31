package logic

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	filesCode     = regexp.MustCompile("^[a-z][a-z0-9_.-]{0,55}$")
	filesDenied   = status.Error(codes.PermissionDenied, "私有文件访问未授权")
	filesBad      = status.Error(codes.InvalidArgument, "私有文件参数无效")
	filesConflict = status.Error(codes.FailedPrecondition, "文件或分类状态不允许操作")
	filesMissing  = status.Error(codes.NotFound, "私有文件或分类不存在")
)

// filesText 限制展示文本长度并禁止不可见控制符。
func filesText(value string, n int, required bool) bool {
	return (!required || strings.TrimSpace(value) != "") && utf8.ValidString(value) && utf8.RuneCountInString(value) <= n && strings.IndexFunc(value, unicode.IsControl) < 0
}

// filesPage 统一两类列表的页码、条数及关键字校验。
func filesPage(page, size int32, keyword string) bool {
	return page > 0 && size > 0 && size <= 100 && filesText(keyword, 128, false)
}

// filesCategory 允许显式停用和零排序，禁止遗漏状态或名称。
func filesCategory(name, description string, enabled *bool, order *int32) bool {
	return enabled != nil && order != nil && filesText(name, 100, true) && filesText(description, 500, false)
}

// filesError 将底层存储错误映射为固定的状态，不向调用方暴露内部路径或错误原文。
func filesError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, model.ErrFileDuplicate):
		return status.Error(codes.AlreadyExists, "分类编码已存在")
	case errors.Is(err, model.ErrFileState):
		return filesConflict
	case errors.Is(err, sql.ErrNoRows):
		return filesMissing
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return fileUnavailable
	}
}

// filesTx 调用方显式指定只读或写入，分类本身不依赖文件存储是否可用。
func filesTx[T any](ctx context.Context, s *svc.ServiceContext, readOnly bool, run func(model.Files) (*T, error)) (*T, error) {
	var out *T
	// 在选定的事务内绑定当前服务桶，任何错误均不得提交部分结果。
	err := svc.WithTx(ctx, s, readOnly, func(tx *sql.Tx) error {
		store := model.Files{Tx: tx}
		if s.Files != nil {
			store.Bucket = s.Files.Name()
		}
		var err error
		out, err = run(store)
		return err
	})
	if err != nil {
		return nil, filesError(err)
	}
	return out, nil
}

// filesTarget 只在当前桶里接受会话主体和明确的文件主键，保留历史主键零值。
func filesTarget(s *svc.ServiceContext, in *pb.PrivateFileTarget) error {
	if in.GetActorId() <= 0 {
		return filesDenied
	}
	if in.Id == nil {
		return filesBad
	}
	if s == nil || s.Files == nil || s.Files.Name() == "" {
		return fileUnavailable
	}
	return nil
}

// filesObject 读取元数据时按上传人范围筛选，领取或下载另要求分类启用、文件就绪且核验信息完整。
func filesObject(ctx context.Context, s *svc.ServiceContext, in *pb.PrivateFileTarget, ready bool) (*model.PrivateObject, error) {
	if err := filesTarget(s, in); err != nil {
		return nil, err
	}
	// 文件读取只访问当前授权范围。
	obj, err := filesTx(ctx, s, true, func(store model.Files) (*model.PrivateObject, error) { return store.Object(ctx, in, false) })
	if err != nil {
		return nil, err
	}
	if ready && (!obj.Enabled || obj.Info.Status != "ready" || obj.Info.VerifiedAt == nil || len(obj.Info.Sha256) != 64 || obj.Info.Size <= 0 || obj.Info.Size > deviceFileLimit) {
		return nil, filesConflict
	}
	return obj, nil
}

// 未配置共享密钥时，短期链接仅在本进程存活期间有效。
var filesLocalKey = [32]byte{}

// init 为独立的私有文件用途生成进程密钥，不沿用认证凭据。
func init() { rand.Read(filesLocalKey[:]) }

const filesLifetime = int64(300)

// filesMAC 通过独立的 HMAC-SHA256 密钥绑定入口、用户、文件和失效时间。
func filesMAC(actor, id, expires int64) ([]byte, error) {
	key := filesLocalKey[:]
	if raw := os.Getenv("IOT_PLATFORM_FILE_LINK_KEY"); raw != "" {
		b, err := base64.StdEncoding.Strict().DecodeString(raw)
		if err != nil || len(b) != 32 || base64.StdEncoding.EncodeToString(b) != raw {
			return nil, fileUnavailable
		}
		key = b
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("platform/private-file/web/v1"))
	var fields [24]byte
	binary.BigEndian.PutUint64(fields[:8], uint64(actor))
	binary.BigEndian.PutUint64(fields[8:16], uint64(id))
	binary.BigEndian.PutUint64(fields[16:], uint64(expires))
	mac.Write(fields[:])
	return mac.Sum(nil), nil
}

// filesIssue 返回不可替换用户、目标及到期时间的短时票据，票据不落库。
func filesIssue(actor, id, now int64) (*pb.PrivateFileLink, error) {
	expires := now + filesLifetime
	signature, err := filesMAC(actor, id, expires)
	if err != nil {
		return nil, err
	}
	var raw [40]byte
	binary.BigEndian.PutUint64(raw[:8], uint64(expires))
	copy(raw[8:], signature)
	return &pb.PrivateFileLink{Ticket: base64.RawURLEncoding.EncodeToString(raw[:]), ExpiresAt: expires}, nil
}

// filesCheck 到期秒起拒绝使用，异常回拨和缺失签名同样不得放行。
func filesCheck(actor, id int64, ticket string, now int64) error {
	if len(ticket) != 54 {
		return filesDenied
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(ticket)
	if err != nil || len(raw) != 40 {
		return filesDenied
	}
	expires := int64(binary.BigEndian.Uint64(raw[:8]))
	if expires <= now || expires > now+filesLifetime {
		return filesDenied
	}
	signature, err := filesMAC(actor, id, expires)
	if err != nil {
		return err
	}
	if !hmac.Equal(signature, raw[8:]) {
		return filesDenied
	}
	return nil
}
