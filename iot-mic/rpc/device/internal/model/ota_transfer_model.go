package model

import (
	"context"
	"database/sql"
	"errors"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
	"strconv"
)

// lockDevice 与心跳、状态变更和升级进度统一先锁设备，避免并发领取。
func (s OtaStore) lockDevice(ctx context.Context, id int64) error {
	return s.Tx.QueryRowContext(ctx, "SELECT id FROM device.device WHERE id=$1 FOR UPDATE", id).Scan(&id)
}

// ReleaseOtaBatch 前一批传输结束后才允许放行下一批，继续时重新记录批准人。
func (s OtaStore) ReleaseOtaBatch(ctx context.Context, in *pb.OtaTargetAction) (*pb.OtaSaved, error) {
	return s.changeBatch(ctx, in, false)
}

// PauseOtaBatch 暂停只阻止后续领取，保留在途应答。
func (s OtaStore) PauseOtaBatch(ctx context.Context, in *pb.OtaTargetAction) (*pb.OtaSaved, error) {
	return s.changeBatch(ctx, in, true)
}

// changeBatch 锁住批次后按整批目标范围授权，部分可见不得操作整批。
func (s OtaStore) changeBatch(ctx context.Context, in *pb.OtaTargetAction, pause bool) (*pb.OtaSaved, error) {
	all, ids := VisibleIDs(in.Access)
	var task int64
	var state string
	var prior bool
	err := s.Tx.QueryRowContext(ctx, `SELECT b.task_id,b.status,EXISTS(SELECT FROM device.ota_batch p WHERE p.task_id=b.task_id
 AND p.sequence_no<b.sequence_no AND p.status NOT IN ('finished','cancelled'))
 FROM device.ota_batch b WHERE b.id=$1 AND ($2 OR NOT EXISTS(SELECT FROM device.ota_target x WHERE x.batch_id=b.id AND NOT (x.device_id=ANY(coalesce($3::bigint[],'{}')))))
 FOR UPDATE OF b`, in.Id, all, ids).Scan(&task, &state, &prior)
	if err != nil {
		return nil, err
	}
	if prior || pause && state != "running" || !pause && state != "waiting" && state != "paused" {
		return nil, status.Error(codes.FailedPrecondition, "当前批次不可操作")
	}
	next := "running"
	if pause {
		next = "paused"
	}
	if _, err = s.Tx.ExecContext(ctx, `UPDATE device.ota_batch SET status=$2,approved_by=CASE WHEN $2='running' THEN $3 ELSE approved_by END,
 approved_at=CASE WHEN $2='running' THEN statement_timestamp() ELSE approved_at END,updated_at=statement_timestamp() WHERE id=$1`, in.Id, next, in.Access.ActorId); err != nil {
		return nil, err
	}
	_, err = s.Tx.ExecContext(ctx, "UPDATE device.ota_task SET status=$2,updated_at=statement_timestamp() WHERE id=$1", task, next)
	return &pb.OtaSaved{Id: in.Id}, err
}

// ClaimOtaTransfer 网关只能领取一次。设备锁和批次锁在授权复核及状态推进期间保持有效。
func (s OtaStore) ClaimOtaTransfer(ctx context.Context, in *pb.OtaClaim) (*pb.OtaTransfer, error) {
	if err := s.lockDevice(ctx, in.DeviceId); err != nil {
		return nil, err
	}
	var busy bool
	if err := s.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.ota_target WHERE device_id=$1
 AND (status IN ('sending','awaiting_ack') OR protected_until>statement_timestamp()))`, in.DeviceId).Scan(&busy); err != nil {
		return nil, err
	}
	if busy {
		return nil, status.Error(codes.FailedPrecondition, "设备传输中或处于安装保护期")
	}
	var target, batch, firmware, actor int64
	err := s.Tx.QueryRowContext(ctx, `SELECT x.id,b.id,t.firmware_id,b.approved_by FROM device.ota_target x
 JOIN device.ota_batch b ON b.id=x.batch_id JOIN device.ota_task t ON t.id=x.task_id
 WHERE x.device_id=$1 AND x.status='waiting' AND b.status='running' AND b.approved_by IS NOT NULL AND t.status='running'
 ORDER BY b.approved_at,x.id LIMIT 1 FOR UPDATE OF b,x`, in.DeviceId).Scan(&target, &batch, &firmware, &actor)
	if err != nil {
		return nil, err
	}
	if s.Identity == nil {
		return nil, status.Error(codes.Unavailable, "授权复核不可用")
	}
	grant, err := s.Identity.CheckUpgradeGrant(ctx, &identity.CheckUpgradeGrantRequest{ActorId: actor, DeviceId: in.DeviceId})
	if err != nil {
		return nil, status.Error(codes.Unavailable, "无法确认放行授权")
	}
	if !grant.GetAllowed() {
		return nil, status.Error(codes.PermissionDenied, "放行授权已失效")
	}
	w, err := s.firmware(ctx, firmware)
	if err != nil {
		return nil, err
	}
	m, err := s.match(ctx, in.DeviceId, w)
	if err != nil {
		return nil, err
	}
	if m.reason != "" {
		// 实报条件已经变化，结束此目标并保留复核依据，绝不返回文件。
		if _, err = s.Tx.ExecContext(ctx, "UPDATE device.ota_target SET status='failed',reason=$2,updated_at=statement_timestamp() WHERE id=$1", target, m.reason); err != nil {
			return nil, err
		}
		return &pb.OtaTransfer{}, s.finishBatch(ctx, batch)
	}
	if _, err = s.Tx.ExecContext(ctx, "UPDATE device.ota_target SET status='sending',updated_at=statement_timestamp() WHERE id=$1", target); err != nil {
		return nil, err
	}
	return &pb.OtaTransfer{TargetId: target, FileId: w.file, Version: w.version, Sha256: w.sha, Size: w.size}, nil
}

// protectionSeconds 非法配置回落到十分钟，禁止用负值跳过保护。
func protectionSeconds() int {
	n, err := strconv.Atoi(os.Getenv("IOT_OTA_PROTECTION_SECONDS"))
	if err != nil || n < 1 || n > 86400 {
		return 600
	}
	return n
}

// ReportOtaProgress 仅允许在途目标单调前进，传输完成的时间取自数据库。
func (s OtaStore) ReportOtaProgress(ctx context.Context, in *pb.OtaProgress) (*pb.OtaSaved, error) {
	if !validOtaProgress(in) {
		return nil, status.Error(codes.InvalidArgument, "传输状态或进度无效")
	}
	if err := s.lockDevice(ctx, in.DeviceId); err != nil {
		return nil, err
	}
	var batch int64
	err := s.Tx.QueryRowContext(ctx, `SELECT b.id FROM device.ota_batch b JOIN device.ota_target x ON x.batch_id=b.id
 WHERE x.id=$1 AND x.device_id=$2 FOR UPDATE OF b`, in.TargetId, in.DeviceId).Scan(&batch)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.Tx.QueryRowContext(ctx, `UPDATE device.ota_target SET status=$3,progress=$4,reason=nullif($5,''),
 transferred_at=CASE WHEN $3='transferred' THEN statement_timestamp() END,
 protected_until=CASE WHEN $3='transferred' THEN statement_timestamp()+make_interval(secs=>$6) END,
 updated_at=statement_timestamp() WHERE id=$1 AND device_id=$2 AND status IN ('sending','awaiting_ack')
 AND NOT (status='awaiting_ack' AND $3='sending') AND progress<=$4 RETURNING id`, in.TargetId, in.DeviceId, in.Status, in.Progress, in.Reason, protectionSeconds()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.FailedPrecondition, "进度倒退或目标已结束")
	}
	if err != nil {
		return nil, err
	}
	if in.Status == "failed" || in.Status == "transferred" {
		err = s.finishBatch(ctx, batch)
	}
	return &pb.OtaSaved{Id: id}, err
}

// validOtaProgress 故障原因仅允许稳定的分类码，不将网关原文带进日志和界面。
func validOtaProgress(in *pb.OtaProgress) bool {
	if in.Progress < 0 || in.Progress > 100 {
		return false
	}
	switch in.Status {
	case "sending", "awaiting_ack":
		return in.Progress < 100 && in.Reason == ""
	case "transferred":
		return in.Progress == 100 && in.Reason == ""
	case "failed":
		switch in.Reason {
		case "timeout", "rejected", "offline", "checksum", "transfer_error":
			return in.Progress < 100
		}
	}
	return false
}

// finishBatch 持有批次行锁时检查剩余目标，禁止自动放行下一批。
func (s OtaStore) finishBatch(ctx context.Context, batch int64) error {
	var task int64
	err := s.Tx.QueryRowContext(ctx, `UPDATE device.ota_batch b SET status='finished',updated_at=statement_timestamp()
 WHERE b.id=$1 AND NOT EXISTS(SELECT FROM device.ota_target x WHERE x.batch_id=b.id AND x.status IN ('waiting','sending','awaiting_ack')) RETURNING task_id`, batch).Scan(&task)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.Tx.ExecContext(ctx, `UPDATE device.ota_task t SET status=CASE WHEN EXISTS(SELECT FROM device.ota_batch b
 WHERE b.task_id=t.id AND b.status='waiting') THEN 'approved' ELSE 'closed' END,updated_at=statement_timestamp() WHERE t.id=$1`, task)
	return err
}
