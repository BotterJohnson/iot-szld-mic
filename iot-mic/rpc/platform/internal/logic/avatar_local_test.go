package logic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// testAvatarBucket 保存最近上传的合成图片，用于模拟对象回读损坏。
type testAvatarBucket struct {
	key         string
	content     []byte
	corrupt     bool
	otherBucket bool
}

// Name 隔离测试元数据，避免访问已有文件。
func (b *testAvatarBucket) Name() string {
	if b.otherBucket {
		return "other-avatar-test"
	}
	return "avatar-test"
}

// Put 复制原始内容，避免测试替身与调用方共享数据。
func (b *testAvatarBucket) Put(_ context.Context, key, _ string, content []byte) error {
	b.key, b.content = key, bytes.Clone(content)
	return nil
}

// Open 可返回相同长度但摘要不同的内容，验证服务确实比对了摘要。
func (b *testAvatarBucket) Open(_ context.Context, key string) (io.ReadCloser, error) {
	if key != b.key {
		return nil, os.ErrNotExist
	}
	data := bytes.Clone(b.content)
	if b.corrupt {
		data[0] ^= 1
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// TestLocalAvatarMetadata 用回滚事务核验头像登记、替换及异常回读，不写实际对象桶。
func TestLocalAvatarMetadata(t *testing.T) {
	if os.Getenv("IOT_PLATFORM_AVATAR_TEST") != "1" {
		t.Skip("仅在显式启用时连接本地开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开始本地开发库事务")
	}
	// 回滚所有测试记录，包括首次使用时的分类。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("开发库事务回滚失败")
		}
	}()
	var database string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}
	bucket := &testAvatarBucket{}
	sc := &svc.ServiceContext{DB: tx, Avatars: bucket}
	store, read := NewStoreAvatarLogic(ctx, sc), NewReadAvatarLogic(ctx, sc)
	req := &pb.StoreAvatarRequest{ActorId: idgen.Platform(), Client: "mini", TargetId: -42, Content: avatarPNG(t, 2, 3)}
	stored, err := store.StoreAvatar(req)
	if err != nil || stored == nil || !avatarkey.Valid(req.Client, req.TargetId, stored.ObjectKey) ||
		stored.MediaType != "image/png" || stored.Size != int64(len(req.Content)) || len(stored.Sha256) != 64 {
		t.Fatalf("未正确登记并发布头像，错误 %v", err)
	}
	query := &pb.ReadAvatarRequest{Client: req.Client, TargetId: req.TargetId, ObjectKey: stored.ObjectKey}
	bucket.otherBucket = true
	if got, err := read.ReadAvatar(query); got != nil || status.Code(err) != codes.NotFound {
		t.Fatal("不得跨桶读取头像")
	}
	bucket.otherBucket = false
	got, err := read.ReadAvatar(query)
	if err != nil || got == nil || !bytes.Equal(got.Content, req.Content) || got.MediaType != "image/png" {
		t.Fatal("未能按目标账号取回原始图片")
	}
	bucket.corrupt = true
	readCtx := errtrace.Begin(ctx)
	if got, err := NewReadAvatarLogic(readCtx, sc).ReadAvatar(query); got != nil || status.Code(err) != codes.Unavailable {
		t.Fatal("不应下发损坏的图片")
	}
	uploadCtx := errtrace.Begin(ctx)
	if bad, err := NewStoreAvatarLogic(uploadCtx, sc).StoreAvatar(req); bad != nil || status.Code(err) != codes.Unavailable || bucket.key == stored.ObjectKey {
		t.Fatal("回读失败的替换不能发布或复用旧键")
	}
	if errtrace.FirstReason(readCtx) != "avatar_digest_mismatch" || errtrace.FirstReason(uploadCtx) != "avatar_digest_mismatch" {
		t.Fatal("读取和上传核验都应区分摘要不一致与存储不可用")
	}
	bucket.corrupt = false
	query.ObjectKey = bucket.key
	pendingCtx := errtrace.Begin(ctx)
	if got, err := NewReadAvatarLogic(pendingCtx, sc).ReadAvatar(query); got != nil || status.Code(err) != codes.NotFound ||
		errtrace.FirstReason(pendingCtx) != "avatar_not_ready_or_missing" {
		t.Fatal("未完成验证的对象不可读取")
	}
	var pending bool
	if err := tx.QueryRowContext(ctx, "SELECT status='pending' AND verified_at IS NULL AND uploaded_by=$1 FROM platform.sys_file WHERE bucket=$2 AND object_key=$3",
		req.ActorId, bucket.Name(), bucket.key).Scan(&pending); err != nil || !pending {
		t.Fatal("验证失败后应保留上传人和待核验记录")
	}
	for _, embedded := range []bool{false, true} {
		base := avatarJPEG(t, embedded)
		hash := sha256.Sum256(base)
		for _, trailer := range [][]byte{nil, []byte("extra"), {1, 2, 0xff, 0xd9}} {
			req.Content = append(bytes.Clone(base), trailer...)
			saved, err := store.StoreAvatar(req)
			if err != nil || saved == nil || saved.Size != int64(len(base)) || saved.Sha256 != hex.EncodeToString(hash[:]) ||
				saved.MediaType != "image/jpeg" || !bytes.Equal(bucket.content, base) {
				t.Fatal("存储内容与摘要应只包含原始 JPEG 至主图结束标记，不可重编码或保留尾部数据")
			}
		}
	}
}
