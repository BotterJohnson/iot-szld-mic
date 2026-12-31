package logic

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const deviceFileLimit = 2 << 20

var (
	badDeviceFile   = status.Error(codes.InvalidArgument, "文件参数或内容无效")
	fileUnavailable = status.Error(codes.Unavailable, "私有文件暂不可用")
)

// deviceContentType 限制用途和大小。固件要求核对上传者提供的摘要，图片限实际可解码的 PNG 和 JPEG。
func deviceContentType(in *pb.StoreDeviceFileRequest) (string, error) {
	if in.GetActorId() <= 0 || len(in.Content) == 0 || len(in.Content) > deviceFileLimit || strings.TrimSpace(in.Name) == "" || !utf8.ValidString(in.Name) || utf8.RuneCountInString(in.Name) > 255 || strings.ContainsAny(in.Name, "/\\") || strings.IndexFunc(in.Name, unicode.IsControl) >= 0 {
		return "", badDeviceFile
	}
	switch in.Purpose {
	case "firmware":
		if !strings.EqualFold(in.Sha256, fmt.Sprintf("%x", sha256.Sum256(in.Content))) {
			return "", badDeviceFile
		}
		return "application/octet-stream", nil
	case "fault":
		cfg, format, err := image.DecodeConfig(bytes.NewReader(in.Content))
		if err != nil || (format != "png" && format != "jpeg") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 16000000 {
			return "", badDeviceFile
		}
		if _, _, err = image.Decode(bytes.NewReader(in.Content)); err != nil {
			return "", badDeviceFile
		}
		return "image/" + format, nil
	}
	return "", badDeviceFile
}

// uploadDeviceFile 先创建待核验记录，私有桶回读字节一致后才允许业务绑定。失败记录保持不可用。
func uploadDeviceFile(ctx context.Context, s *svc.ServiceContext, in *pb.StoreDeviceFileRequest) (*pb.StoredDeviceFile, error) {
	mime, err := deviceContentType(in)
	if err != nil {
		return nil, err
	}
	if s.DB == nil || s.Files == nil {
		return nil, fileUnavailable
	}
	category, title := "device_"+in.Purpose, "设备故障图片"
	if in.Purpose == "firmware" {
		title = "设备升级固件"
	}
	return persistPrivateFile(ctx, s, in, mime, category, title)
}

// persistPrivateFile 复用平台待核验流程，调用方根据业务入口固定分类和私有目录。
func persistPrivateFile(ctx context.Context, s *svc.ServiceContext, in *pb.StoreDeviceFileRequest, mime, category, title string) (*pb.StoredDeviceFile, error) {
	var err error
	if _, err = s.DB.ExecContext(ctx, `INSERT INTO platform.sys_file_category(id,code,name,created_by) VALUES($1,$2,$3,$4) ON CONFLICT(code) DO NOTHING`, idgen.Platform(), category, title, in.ActorId); err != nil {
		return nil, fileUnavailable
	}
	id := idgen.Platform()
	key := fmt.Sprintf("device-files/%s/%d/%s", in.Purpose, id, rand.Text())
	result, err := s.DB.ExecContext(ctx, `INSERT INTO platform.sys_file(id,category_id,bucket,object_key,original_name,size_bytes,mime_type,uploaded_by)
 SELECT $1,id,$2,$3,$4,$5,$6,$7 FROM platform.sys_file_category WHERE code=$8 AND enabled FOR SHARE`, id, s.Files.Name(), key, in.Name, len(in.Content), mime, in.ActorId, category)
	if err != nil {
		return nil, fileUnavailable
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return nil, status.Error(codes.FailedPrecondition, "文件分类不可用")
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(in.Content))
	if err = s.Files.Put(ctx, key, mime, in.Content); err != nil {
		return nil, fileUnavailable
	}
	if _, err = verifiedBytes(ctx, s.Files, key, int64(len(in.Content)), sum); err != nil {
		return nil, err
	}
	result, err = s.DB.ExecContext(ctx, `UPDATE platform.sys_file SET sha256=$1,status='ready',verified_at=statement_timestamp() WHERE id=$2 AND status='pending'`, sum, id)
	if err != nil {
		return nil, fileUnavailable
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return nil, fileUnavailable
	}
	return &pb.StoredDeviceFile{Id: id, Sha256: sum, Size: int64(len(in.Content)), Mime: mime}, nil
}

// verifiedBytes 内容交付前再次对照文件大小和摘要，不信任对象存储的响应头。
func verifiedBytes(ctx context.Context, bucket svc.AvatarBucket, key string, size int64, sum string) ([]byte, error) {
	if size <= 0 || size > deviceFileLimit {
		return nil, fileUnavailable
	}
	body, err := bucket.Open(ctx, key)
	if err != nil {
		return nil, fileUnavailable
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, size+1))
	if err != nil || int64(len(data)) != size || fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
		return nil, fileUnavailable
	}
	return data, nil
}

// readDeviceFile 将用途、本机桶名和有效状态纳入查询。固件另核对领取中的设备及目标，不返回存储键。
func readDeviceFile(ctx context.Context, s *svc.ServiceContext, id int64, job *pb.OtaFileRequest) ([]byte, string, string, error) {
	if s.DB == nil || s.Files == nil {
		return nil, "", "", fileUnavailable
	}
	query := `SELECT f.object_key,f.size_bytes,f.sha256,f.mime_type FROM platform.sys_file f JOIN platform.sys_file_category c ON c.id=f.category_id
 WHERE f.id=$1 AND f.bucket=$2 AND f.status='ready' AND c.enabled`
	args := []any{id, s.Files.Name()}
	if job == nil {
		query += ` AND c.code='device_fault' AND f.mime_type IN ('image/jpeg','image/png') AND EXISTS(SELECT FROM device.fault_attachment a WHERE a.file_id=f.id)`
	} else {
		query += ` AND c.code='device_firmware' AND EXISTS(
     SELECT FROM device.ota_target x JOIN device.ota_task t ON t.id=x.task_id JOIN device.firmware w ON w.id=t.firmware_id
     WHERE x.id=$3 AND x.device_id=$4 AND w.file_id=f.id AND x.status='sending' AND w.enabled)`
		args = append(args, job.TargetId, job.DeviceId)
	}
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", "", fileUnavailable
	}
	defer rows.Close()
	return deliverPrivateFile(ctx, s, rows)
}

// deliverPrivateFile 仅在来源查询已确认分类和访问条件后复核存储原文。
func deliverPrivateFile(ctx context.Context, s *svc.ServiceContext, rows *sql.Rows) ([]byte, string, string, error) {
	var key, mime, sum string
	var size int64
	if !rows.Next() {
		if rows.Err() != nil {
			return nil, "", "", fileUnavailable
		}
		return nil, "", "", status.Error(codes.NotFound, "文件不存在")
	}
	if err := rows.Scan(&key, &size, &sum, &mime); err != nil {
		return nil, "", "", fileUnavailable
	}
	rows.Close()
	data, err := verifiedBytes(ctx, s.Files, key, size, sum)
	return data, mime, sum, err
}
