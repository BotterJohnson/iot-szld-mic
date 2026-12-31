package model

import (
	"context"
	"database/sql"
	"errors"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strings"
	"unicode"
	"unicode/utf8"
)

// OtaStore 共享事务以锁定放行依据，执行时向身份服务询问最新权限。
type OtaStore struct {
	Tx       *sql.Tx
	Identity identity.Identity
}

// otaPage 两种清单采用相同上限，关键词只作普通文本查找。
func otaPage(in *pb.OtaPage) error {
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 || utf8.RuneCountInString(in.Keyword) > 128 || strings.IndexFunc(in.Keyword, unicode.IsControl) >= 0 {
		return status.Error(codes.InvalidArgument, "升级分页参数无效")
	}
	return nil
}

// ListFirmware 只展示版本和校验信息，不返回私有对象的存储位置。
func (s OtaStore) ListFirmware(ctx context.Context, in *pb.OtaPage) (*pb.OtaFirmwares, error) {
	if err := otaPage(in); err != nil {
		return nil, err
	}
	rows, err := s.Tx.QueryContext(ctx, `WITH hits AS (
 SELECT w.*,h.code,f.sha256 FROM device.firmware w JOIN device.device_hardware h ON h.id=w.hardware_id
 LEFT JOIN platform.sys_file f ON f.id=w.file_id
 WHERE strpos(lower(w.version),lower($1))>0 OR strpos(lower(h.code),lower($1))>0)
 SELECT n.total,p.id,coalesce(p.hardware_id,0),coalesce(p.code,''),coalesce(p.version,''),
 coalesce(p.file_id,0),coalesce(p.sha256,''),coalesce(p.release_notes,''),coalesce(p.enabled,false)
 FROM (SELECT count(*) total FROM hits)n LEFT JOIN
 (SELECT * FROM hits ORDER BY id DESC LIMIT $2 OFFSET $3)p ON true ORDER BY p.id DESC`,
		strings.TrimSpace(in.Keyword), in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.OtaFirmwares{}
	for rows.Next() {
		var id *int64
		v := &pb.OtaFirmware{}
		if err = rows.Scan(&out.Total, &id, &v.HardwareId, &v.HardwareCode, &v.Version, &v.FileId, &v.Sha256, &v.ReleaseNotes, &v.Enabled); err != nil {
			return nil, err
		}
		if id != nil {
			v.Id = *id
			out.Items = append(out.Items, v)
		}
	}
	return out, rows.Err()
}

// otaFirmware 保存任务需要锁定的版本、硬件和私有文件元数据。
type otaFirmware struct {
	id, hardware, file, size int64
	version, code, sha       string
}

// firmware 预览、设置和执行时都要重新核验当前可用性。共享锁持续到事务结束。
func (s OtaStore) firmware(ctx context.Context, id int64) (otaFirmware, error) {
	var w otaFirmware
	err := s.Tx.QueryRowContext(ctx, `SELECT w.id,w.hardware_id,w.file_id,w.version,h.code,f.size_bytes,f.sha256
 FROM device.firmware w JOIN device.device_hardware h ON h.id=w.hardware_id
 JOIN platform.sys_file f ON f.id=w.file_id JOIN platform.sys_file_category c ON c.id=f.category_id
 WHERE w.id=$1 AND w.enabled AND h.enabled AND c.enabled AND c.code='device_firmware' AND f.status='ready'
 AND f.verified_at IS NOT NULL AND f.sha256 ~ '^[0-9a-f]{64}$' AND f.size_bytes BETWEEN 1 AND 2097152
 FOR SHARE OF w,h,f,c`, id).Scan(&w.id, &w.hardware, &w.file, &w.version, &w.code, &w.size, &w.sha)
	if errors.Is(err, sql.ErrNoRows) {
		err = status.Error(codes.FailedPrecondition, "固件、硬件或文件不可用")
	}
	return w, err
}

// CreateFirmware 校验文件归属和启用中的硬件字典，保留版本号的前导零。
func (s OtaStore) CreateFirmware(ctx context.Context, in *pb.OtaNewFirmware) (*pb.OtaSaved, error) {
	v := strings.TrimSpace(in.Version)
	if in.Enabled == nil || v == "" || utf8.RuneCountInString(v) > 64 || strings.IndexFunc(v, unicode.IsControl) >= 0 || !validNotes(in.ReleaseNotes) {
		return nil, status.Error(codes.InvalidArgument, "版本参数无效")
	}
	if err := CheckDeviceFile(ctx, s.Tx, in.FileId, "firmware", in.Access.ActorId); err != nil {
		return nil, err
	}
	id := idgen.Device()
	err := s.Tx.QueryRowContext(ctx, `INSERT INTO device.firmware(id,hardware_id,version,file_id,release_notes,enabled)
 SELECT $1,id,$3,$4,nullif($5,''),$6 FROM device.device_hardware WHERE id=$2 AND enabled FOR SHARE RETURNING id`,
		id, in.HardwareId, v, in.FileId, strings.TrimSpace(in.ReleaseNotes), *in.Enabled).Scan(&id)
	return &pb.OtaSaved{Id: id}, err
}

// validNotes 允许多行发布说明，限制长度并排除非法数据库字符。
func validNotes(v string) bool {
	return !strings.ContainsRune(v, 0) && utf8.RuneCountInString(v) <= 2000
}

// UpdateFirmware 与预览共享固件行锁，使用后不再允许换文件。
func (s OtaStore) UpdateFirmware(ctx context.Context, in *pb.OtaEditFirmware) (*pb.OtaSaved, error) {
	if in.Enabled == nil || !validNotes(in.ReleaseNotes) {
		return nil, status.Error(codes.InvalidArgument, "固件参数无效")
	}
	var old int64
	var oldNotes string
	var oldEnabled bool
	out := &pb.OtaSaved{Id: in.Id}
	if err := s.Tx.QueryRowContext(ctx, "SELECT file_id,coalesce(release_notes,''),enabled FROM device.firmware WHERE id=$1 FOR UPDATE", in.Id).Scan(&old, &oldNotes, &oldEnabled); err != nil {
		return nil, err
	}
	if oldNotes != strings.TrimSpace(in.ReleaseNotes) {
		out.ChangedFields = append(out.ChangedFields, "release_notes")
	}
	if oldEnabled != *in.Enabled {
		out.ChangedFields = append(out.ChangedFields, "enabled")
	}
	if old == in.FileId && len(out.ChangedFields) == 0 {
		return out, nil
	}
	if old != in.FileId {
		out.ChangedFields = append(out.ChangedFields, "file_id")
		var used bool
		if err := s.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.ota_task WHERE firmware_id=$1) OR EXISTS(SELECT FROM device.ota_setting WHERE firmware_id=$1)`, in.Id).Scan(&used); err != nil {
			return nil, err
		}
		if used {
			return nil, status.Error(codes.FailedPrecondition, "已引用的固件禁止换文件")
		}
		if err := CheckDeviceFile(ctx, s.Tx, in.FileId, "firmware", in.Access.ActorId); err != nil {
			return nil, err
		}
	}
	if _, err := s.Tx.ExecContext(ctx, `UPDATE device.firmware SET file_id=$2,release_notes=nullif($3,''),enabled=$4,updated_at=statement_timestamp() WHERE id=$1`, in.Id, in.FileId, strings.TrimSpace(in.ReleaseNotes), *in.Enabled); err != nil {
		return nil, err
	}
	if *in.Enabled {
		if _, err := s.firmware(ctx, in.Id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// GetOtaSetting 未单独设置的设备默认自动匹配，不会自动放行任务。
func (s OtaStore) GetOtaSetting(ctx context.Context, in *pb.OtaDevice) (*pb.OtaPreference, error) {
	out := &pb.OtaPreference{}
	err := s.Tx.QueryRowContext(ctx, `SELECT coalesce(p.mode,'auto'),p.firmware_id FROM device.device d
 LEFT JOIN device.ota_setting p ON p.device_id=d.id WHERE d.id=$1`, in.Id).Scan(&out.Mode, &out.FirmwareId)
	return out, err
}

// SetOtaSetting 手动指定固件时，必须已有能匹配该固件的实报硬件证据。
func (s OtaStore) SetOtaSetting(ctx context.Context, in *pb.OtaSetPreference) (*pb.OtaSaved, error) {
	if in.Mode != "manual" && (in.Mode != "auto" || in.FirmwareId != nil) {
		return nil, status.Error(codes.InvalidArgument, "升级偏好无效")
	}
	if err := s.lockDevice(ctx, in.Id); err != nil {
		return nil, err
	}
	previous, err := s.GetOtaSetting(ctx, &pb.OtaDevice{Id: in.Id, Access: in.Access})
	if err != nil {
		return nil, err
	}
	out := &pb.OtaSaved{Id: in.Id}
	if previous.Mode != in.Mode {
		out.ChangedFields = append(out.ChangedFields, "mode")
	}
	if (previous.FirmwareId == nil) != (in.FirmwareId == nil) || previous.GetFirmwareId() != in.GetFirmwareId() {
		out.ChangedFields = append(out.ChangedFields, "firmware_id")
	}
	if len(out.ChangedFields) == 0 {
		return out, nil
	}
	if in.FirmwareId != nil {
		w, err := s.firmware(ctx, *in.FirmwareId)
		if err != nil {
			return nil, err
		}
		var ok bool
		if err = s.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.device_state WHERE device_id=$1 AND hardware_id=$2 AND reported_hardware_code=$3 AND last_heartbeat_at IS NOT NULL)`, in.Id, w.hardware, w.code).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok {
			return nil, status.Error(codes.FailedPrecondition, "实报硬件不匹配")
		}
	}
	_, err = s.Tx.ExecContext(ctx, `INSERT INTO device.ota_setting(id,device_id,mode,firmware_id) VALUES($1,$2,$3,$4)
 ON CONFLICT(device_id) DO UPDATE SET mode=excluded.mode,firmware_id=excluded.firmware_id,updated_at=statement_timestamp()`, idgen.Device(), in.Id, in.Mode, in.FirmwareId)
	return out, err
}
