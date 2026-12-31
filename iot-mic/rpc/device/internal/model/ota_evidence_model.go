package model

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ObserveOtaHeartbeat 与设备快照同事务，传输完成之前或同一时刻的心跳不得作为升级证据。
// 后一次升级已开始时，不再将新版本写回更早的升级任务。已确认的证据不回退。
func ObserveOtaHeartbeat(ctx context.Context, tx *sql.Tx, deviceID int64, at time.Time, version string) error {
	if version == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE device.ota_target x SET reported_at=$2,reported_version=$3,updated_at=statement_timestamp()
 FROM device.ota_task t WHERE x.task_id=t.id AND x.device_id=$1 AND x.status='transferred' AND x.transferred_at<$2
 AND (x.reported_at IS NULL OR x.reported_at<$2) AND x.reported_version IS DISTINCT FROM t.target_version
 AND NOT EXISTS (SELECT 1 FROM device.ota_target n WHERE n.device_id=x.device_id AND n.id<>x.id
 AND (n.transferred_at>x.transferred_at OR (n.status IN ('sending','awaiting_ack') AND n.updated_at>x.transferred_at)))`, deviceID, at, version)
	return err
}

// CheckDeviceFile 只读核验平台已验证的文件用途、状态和上传人，不接收客户端提供的存储地址。
// 故障图片与固件登记时只允许绑定本次操作者上传的文件。
func CheckDeviceFile(ctx context.Context, tx *sql.Tx, fileID int64, purpose string, actorID int64) error {
	if (purpose != "fault" && purpose != "firmware") || actorID <= 0 {
		return errors.New("文件用途或操作者无效")
	}
	var ok bool
	return tx.QueryRowContext(ctx, `SELECT true FROM platform.sys_file f JOIN platform.sys_file_category c ON c.id=f.category_id
 WHERE f.id=$1 AND c.code=$2 AND c.enabled AND f.status='ready' AND f.uploaded_by=$3 AND f.verified_at IS NOT NULL
 AND length(f.sha256)=64 AND f.size_bytes>0 AND ($2<>'device_fault' OR f.mime_type IN ('image/jpeg','image/png')) FOR SHARE OF f,c`, fileID, "device_"+purpose, actorID).Scan(&ok)
}
