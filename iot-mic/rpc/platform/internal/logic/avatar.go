package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"

	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var avatarUnavailable = status.Error(codes.Unavailable, "头像存储暂不可用")

// avatarStorageError 只记录固定失败原因，避免把对象地址、元数据或底层错误写入日志。
func avatarStorageError(ctx context.Context, reason errtrace.Reason) error {
	errtrace.RecordFailure(ctx, reason, errtrace.Detail{})
	return avatarUnavailable
}

// storeAvatar 仅接受身份服务已授权的目标，生成新的私有对象，不覆盖原头像。
func storeAvatar(ctx context.Context, sc *svc.ServiceContext, in *pb.StoreAvatarRequest) (*pb.StoredAvatar, error) {
	if in == nil || (in.Client != "web" && in.Client != "mini") {
		errtrace.RecordFailure(ctx, errtrace.AvatarTargetInvalid, errtrace.Detail{})
		return nil, status.Error(codes.InvalidArgument, "无效头像目标")
	}
	content, media, err := validatedAvatar(ctx, in.Content)
	if err != nil {
		return nil, err
	}
	if sc.DB == nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarDBUnavailable)
	}
	if sc.Avatars == nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarBucketUnavailable)
	}
	file := &pb.StoredAvatar{
		ObjectKey: avatarkey.New(in.Client, in.TargetId), MediaType: media,
		Size: int64(len(content)), Sha256: avatarDigest(content),
	}
	// 原开发库可能仅有固件分类，首次上传时补齐专用分类，不更改已有分类状态。
	if _, err := sc.DB.ExecContext(ctx, `INSERT INTO platform.sys_file_category(id,code,name,created_by)
		VALUES ($1,'avatar','头像',$2) ON CONFLICT (code) DO NOTHING`, idgen.Platform(), in.ActorId); err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarCategoryWrite)
	}
	id := idgen.Platform()
	// 内部契约不传客户端文件名，按实际格式登记安全名称。禁用的分类禁止创建新对象。
	result, err := sc.DB.ExecContext(ctx, `INSERT INTO platform.sys_file
		(id,category_id,bucket,object_key,original_name,size_bytes,mime_type,status,uploaded_by)
		SELECT $1,id,$2,$3,$4,$5,$6,'pending',$7 FROM platform.sys_file_category WHERE code='avatar' AND enabled`,
		id, sc.Avatars.Name(), file.ObjectKey, "avatar."+media[len("image/"):], file.Size, media, in.ActorId)
	if err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarPendingWrite)
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return nil, avatarStorageError(ctx, errtrace.AvatarCategoryInactive)
	}
	if err != nil || n != 1 {
		return nil, avatarStorageError(ctx, errtrace.AvatarPendingWrite)
	}
	// 对象存储与数据库无法共享事务。写入或校验失败时保留 pending，禁止发布未核实的对象。
	if err := sc.Avatars.Put(ctx, file.ObjectKey, media, content); err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarObjectPut)
	}
	if _, err := verifiedAvatar(ctx, sc.Avatars, file); err != nil {
		return nil, err
	}
	result, err = sc.DB.ExecContext(ctx, `UPDATE platform.sys_file SET status='ready',verified_at=now(),sha256=$1
		WHERE id=$2 AND bucket=$3 AND object_key=$4 AND status='pending'`, file.Sha256, id, sc.Avatars.Name(), file.ObjectKey)
	if err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarReadyWrite)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return nil, avatarStorageError(ctx, errtrace.AvatarReadyWrite)
	}
	return file, nil
}

// readyAvatar 读取前检查账号归属、原私有桶、头像分类与已核验状态。
func readyAvatar(ctx context.Context, sc *svc.ServiceContext, client string, targetID int64, key string) (*pb.StoredAvatar, error) {
	if !avatarkey.Valid(client, targetID, key) {
		errtrace.RecordFailure(ctx, errtrace.AvatarTargetInvalid, errtrace.Detail{})
		return nil, status.Error(codes.InvalidArgument, "无效头像目标")
	}
	if sc.DB == nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarDBUnavailable)
	}
	if sc.Avatars == nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarBucketUnavailable)
	}
	rows, err := sc.DB.QueryContext(ctx, `SELECT f.mime_type,f.size_bytes,f.sha256
		FROM platform.sys_file f JOIN platform.sys_file_category c ON c.id=f.category_id
		WHERE f.bucket=$1 AND f.object_key=$2 AND f.status='ready' AND c.code='avatar'
		AND f.mime_type IN ('image/jpeg','image/png','image/webp') AND f.size_bytes BETWEEN 1 AND $3`,
		sc.Avatars.Name(), key, maxAvatarBytes)
	if err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarMetadataRead)
	}
	defer rows.Close()
	if !rows.Next() {
		if rows.Err() != nil {
			return nil, avatarStorageError(ctx, errtrace.AvatarMetadataRead)
		}
		errtrace.RecordFailure(ctx, errtrace.AvatarNotReadyOrMissing, errtrace.Detail{})
		return nil, status.Error(codes.NotFound, "头像不存在")
	}
	file := &pb.StoredAvatar{ObjectKey: key}
	if err := rows.Scan(&file.MediaType, &file.Size, &file.Sha256); err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarMetadataRead)
	}
	if err := rows.Close(); err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarMetadataRead)
	}
	return file, nil
}

// readAvatar 保留已有内部字节读取契约，读取前后分别校验归属和内容摘要。
func readAvatar(ctx context.Context, sc *svc.ServiceContext, in *pb.ReadAvatarRequest) (*pb.AvatarContent, error) {
	file, err := readyAvatar(ctx, sc, in.GetClient(), in.GetTargetId(), in.GetObjectKey())
	if err != nil {
		return nil, err
	}
	content, err := verifiedAvatar(ctx, sc.Avatars, file)
	if err != nil {
		return nil, err
	}
	return &pb.AvatarContent{Content: content, MediaType: file.MediaType}, nil
}

// verifiedAvatar 实读对象并核对大小与摘要，最多额外读取一个字节用于识别超长对象。
func verifiedAvatar(ctx context.Context, bucket svc.AvatarBucket, file *pb.StoredAvatar) ([]byte, error) {
	obj, err := bucket.Open(ctx, file.ObjectKey)
	if err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarObjectOpen)
	}
	defer obj.Close()
	data, err := io.ReadAll(io.LimitReader(obj, file.Size+1))
	if err != nil {
		return nil, avatarStorageError(ctx, errtrace.AvatarObjectRead)
	}
	if int64(len(data)) != file.Size {
		// 超长时记录的是实际限量读取的字节数，不继续下载以获取对象总大小。
		errtrace.RecordFailure(ctx, errtrace.AvatarSizeMismatch, errtrace.Detail{
			Format: file.MediaType, ContentBytes: int64(len(data)), ExpectedBytes: file.Size,
		})
		return nil, avatarUnavailable
	}
	if avatarDigest(data) != file.Sha256 {
		return nil, avatarStorageError(ctx, errtrace.AvatarDigestMismatch)
	}
	return data, nil
}

// avatarDigest 统一使用小写十六进制 SHA-256 作为文件内容摘要。
func avatarDigest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
