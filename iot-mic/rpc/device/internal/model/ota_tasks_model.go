package model

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strings"
)

// otaMatch 保存本次实报硬件及未命中时的原因，不从型号推断硬件。
type otaMatch struct {
	code, version *string
	reason        string
}

// match 每次预览和领取使用同一组匹配条件。
func (s OtaStore) match(ctx context.Context, id int64, w otaFirmware) (otaMatch, error) {
	var m otaMatch
	err := s.Tx.QueryRowContext(ctx, `SELECT st.reported_hardware_code,st.firmware_version,CASE
 WHEN d.status<>'enabled' THEN 'device_unavailable'
 WHEN st.last_heartbeat_at IS NULL THEN 'no_heartbeat'
 WHEN st.hardware_id IS DISTINCT FROM $2 OR st.reported_hardware_code IS DISTINCT FROM $3 THEN 'hardware_mismatch'
 WHEN p.mode='manual' AND p.firmware_id IS NOT NULL AND p.firmware_id<>$4 THEN 'preference_mismatch'
 WHEN st.firmware_version=$5 THEN 'already_installed' ELSE '' END
 FROM device.device d LEFT JOIN device.device_state st ON st.device_id=d.id
 LEFT JOIN device.ota_setting p ON p.device_id=d.id WHERE d.id=$1`, id, w.hardware, w.code, w.id, w.version).Scan(&m.code, &m.version, &m.reason)
	return m, err
}

// PreviewOta 先校验整份范围，再按输入顺序去重，只为可升级项分配批次。
func (s OtaStore) PreviewOta(ctx context.Context, in *pb.OtaPreview) (*pb.OtaTaskView, error) {
	if len(in.DeviceIds) == 0 || len(in.DeviceIds) > 200 || in.BatchSize < 1 || in.BatchSize > 200 {
		return nil, status.Error(codes.InvalidArgument, "升级清单或批次大小无效")
	}
	for _, id := range in.DeviceIds {
		if !CanAccess(in.Access, id) {
			return nil, status.Error(codes.NotFound, "设备不存在")
		}
	}
	w, err := s.firmware(ctx, in.FirmwareId)
	if err != nil {
		return nil, err
	}
	task := idgen.Device()
	if _, err = s.Tx.ExecContext(ctx, `INSERT INTO device.ota_task(id,firmware_id,target_version,hardware_id,created_by) VALUES($1,$2,$3,$4,$5)`, task, w.id, w.version, w.hardware, in.Access.ActorId); err != nil {
		return nil, err
	}
	seen := make(map[int64]bool)
	var batch int64
	var count int32
	for _, id := range in.DeviceIds {
		if seen[id] {
			continue
		}
		seen[id] = true
		m, err := s.match(ctx, id, w)
		if err != nil {
			return nil, err
		}
		state := "excluded"
		var hardware, batchID *int64
		if m.reason == "" {
			if count%in.BatchSize == 0 {
				batch = idgen.Device()
				if _, err = s.Tx.ExecContext(ctx, `INSERT INTO device.ota_batch(id,task_id,sequence_no) VALUES($1,$2,$3)`, batch, task, 1+count/in.BatchSize); err != nil {
					return nil, err
				}
			}
			count++
			state = "waiting"
			hardware = &w.hardware
			batchID = &batch
		}
		if _, err = s.Tx.ExecContext(ctx, `INSERT INTO device.ota_target(id,task_id,batch_id,device_id,hardware_id,hardware_code,original_version,status,reason)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,nullif($9,''))`, idgen.Device(), task, batchID, id, hardware, m.code, m.version, state, m.reason); err != nil {
			return nil, err
		}
	}
	if count == 0 {
		if _, err = s.Tx.ExecContext(ctx, "UPDATE device.ota_task SET status='closed' WHERE id=$1", task); err != nil {
			return nil, err
		}
	}
	return s.GetOtaTask(ctx, &pb.OtaTaskQuery{Access: in.Access, Id: task})
}

// ListOtaTasks 分页和待复核计数均以本次动作可见的设备子集为准。
func (s OtaStore) ListOtaTasks(ctx context.Context, in *pb.OtaPage) (*pb.OtaTasks, error) {
	if err := otaPage(in); err != nil {
		return nil, err
	}
	all, ids := VisibleIDs(in.Access)
	rows, err := s.Tx.QueryContext(ctx, `WITH hits AS (
 SELECT t.id,t.target_version,t.status,t.created_at,count(*) AS amount,
 count(*) FILTER(WHERE (r.status='failed' OR r.confirmation='mismatch') AND x.reviewed_at IS NULL) AS pending
 FROM device.ota_task t JOIN device.ota_result r ON r.task_id=t.id JOIN device.ota_target x ON x.id=r.id
 WHERE ($1 OR r.device_id=ANY($2::bigint[])) AND strpos(lower(t.target_version),lower($3))>0 GROUP BY t.id)
 SELECT n.total,p.id,coalesce(p.target_version,''),coalesce(p.status,''),coalesce(p.amount,0),coalesce(p.pending,0),
 coalesce(floor(extract(epoch from p.created_at))::bigint,0)
 FROM (SELECT count(*) total FROM hits)n LEFT JOIN (SELECT * FROM hits ORDER BY id DESC LIMIT $4 OFFSET $5)p ON true ORDER BY p.id DESC`,
		all, ids, strings.TrimSpace(in.Keyword), in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.OtaTasks{}
	for rows.Next() {
		var id *int64
		v := &pb.OtaTaskSummary{}
		if err = rows.Scan(&out.Total, &id, &v.Version, &v.Status, &v.Total, &v.PendingReview, &v.CreatedAt); err != nil {
			return nil, err
		}
		if id != nil {
			v.Id = *id
			out.Items = append(out.Items, v)
		}
	}
	return out, rows.Err()
}

// GetOtaTask 保留复核和版本证据，无权读取版本的角色只看到判定结果。
func (s OtaStore) GetOtaTask(ctx context.Context, in *pb.OtaTaskQuery) (*pb.OtaTaskView, error) {
	all, ids := VisibleIDs(in.Access)
	rows, err := s.Tx.QueryContext(ctx, `SELECT t.target_version,t.status,x.id,x.device_id,x.batch_id,coalesce(b.sequence_no,0),
 coalesce(b.status,''),x.status,coalesce(x.reason,''),x.progress,r.confirmation,
 floor(extract(epoch from x.transferred_at))::bigint,floor(extract(epoch from x.protected_until))::bigint,
 floor(extract(epoch from x.reported_at))::bigint,x.reported_version,x.original_version,
 floor(extract(epoch from x.reviewed_at))::bigint
 FROM device.ota_task t JOIN device.ota_target x ON x.task_id=t.id JOIN device.ota_result r ON r.id=x.id
 LEFT JOIN device.ota_batch b ON b.id=x.batch_id WHERE t.id=$1 AND ($2 OR x.device_id=ANY($3::bigint[])) ORDER BY x.id`, in.Id, all, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.OtaTaskView{Id: in.Id}
	for rows.Next() {
		v := &pb.OtaTargetView{}
		if err = rows.Scan(&out.Version, &out.Status, &v.Id, &v.DeviceId, &v.BatchId, &v.SequenceNo, &v.BatchStatus, &v.Status, &v.Reason, &v.Progress, &v.Confirmation, &v.TransferredAt, &v.ProtectedUntil, &v.ReportedAt, &v.ReportedVersion, &v.OriginalVersion, &v.ReviewedAt); err != nil {
			return nil, err
		}
		if in.PendingOnly && (v.ReviewedAt != nil || v.Status != "failed" && v.Confirmation != "mismatch") {
			continue
		}
		if !CanRead(in.Access, v.DeviceId, "firmware_version") {
			v.ReportedVersion = nil
			v.OriginalVersion = nil
		}
		out.Items = append(out.Items, v)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if out.Status == "" {
		return nil, status.Error(codes.NotFound, "任务不存在")
	}
	return out, nil
}

// ReviewOtaTarget 复核标记只写一次，不改变传输状态与心跳证据。
func (s OtaStore) ReviewOtaTarget(ctx context.Context, in *pb.OtaTargetAction) (*pb.OtaSaved, error) {
	all, ids := VisibleIDs(in.Access)
	var id int64
	err := s.Tx.QueryRowContext(ctx, `UPDATE device.ota_target x SET reviewed_at=statement_timestamp(),reviewed_by=$2,updated_at=statement_timestamp()
 FROM device.ota_task t WHERE t.id=x.task_id AND x.id=$1 AND ($3 OR x.device_id=ANY($4::bigint[]))
 AND x.reviewed_at IS NULL AND (x.status='failed' OR x.reported_version<>t.target_version) RETURNING x.id`, in.Id, in.Access.ActorId, all, ids).Scan(&id)
	return &pb.OtaSaved{Id: id}, err
}
