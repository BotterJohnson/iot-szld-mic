package model

import (
	"context"
	"database/sql"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// Report 所有私有图片都经核验后才创建故障与关联，任一写入失败整笔回滚。
func (o Operations) Report(ctx context.Context, id, actor int64, description string, files []int64) (int64, error) {
	for _, file := range files {
		if err := CheckDeviceFile(ctx, o.Tx, file, "fault", actor); err != nil {
			return 0, err
		}
	}
	fault := idgen.Device()
	if _, err := o.Tx.ExecContext(ctx, "INSERT INTO device.fault(id,device_id,reported_by,description) VALUES($1,$2,$3,$4)", fault, id, actor, description); err != nil {
		return 0, err
	}
	for _, file := range files {
		if _, err := o.Tx.ExecContext(ctx, "INSERT INTO device.fault_attachment(id,fault_id,file_id) VALUES($1,$2,$3)", idgen.Device(), fault, file); err != nil {
			return 0, err
		}
	}
	return fault, nil
}

// VerifyImage 单靠图片编号不能读取，必须存在本设备的故障附件关联。
func (o Operations) VerifyImage(ctx context.Context, id, file int64) (bool, error) {
	var allowed bool
	err := o.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.fault_attachment a JOIN device.fault f ON f.id=a.fault_id
        WHERE a.file_id=$1 AND f.device_id=$2)`, file, id).Scan(&allowed)
	return allowed, err
}

// Repair 加锁核对设备归属和未结案状态，每次追加独立记录，最终处理结果与关闭时间一起落库。
func (o Operations) Repair(ctx context.Context, id, fault, actor int64, detail, resolution string) error {
	var state string
	if err := o.Tx.QueryRowContext(ctx, "SELECT status FROM device.fault WHERE id=$1 AND device_id=$2 FOR UPDATE", fault, id).Scan(&state); err != nil {
		return err
	}
	if state == "closed" {
		return ErrOpsConflict
	}
	if resolution != "" {
		detail = resolution
	}
	if _, err := o.Tx.ExecContext(ctx, `INSERT INTO device.repair_record(id,fault_id,operator_id,detail,created_at)
        VALUES($1,$2,$3,$4,statement_timestamp())`, idgen.Device(), fault, actor, detail); err != nil {
		return err
	}
	_, err := o.Tx.ExecContext(ctx, `UPDATE device.fault SET
        status=CASE WHEN $2::text='' THEN 'processing' ELSE 'closed' END,
        resolution=nullif($2,''),closed_at=CASE WHEN $2<>'' THEN statement_timestamp() END,
        updated_at=statement_timestamp() WHERE id=$1`, fault, resolution)
	return err
}

const faultColumns = "id,description,status,created_at,closed_at,resolution"

// readFault 展示人工故障单，不返回操作者个人信息。
func readFault(row interface{ Scan(...any) error }) (*pb.OpsFault, error) {
	f := &pb.OpsFault{}
	var created time.Time
	var closed sql.NullTime
	if err := row.Scan(&f.Id, &f.Description, &f.Status, &created, &closed, &f.Resolution); err != nil {
		return nil, err
	}
	f.CreatedAtMs = created.UnixMilli()
	f.ClosedAtMs = opsMillis(closed)
	return f, nil
}

// Faults 分页返回本机的人工故障，既有自动告警不在本入口触发或合并。
func (o Operations) Faults(ctx context.Context, id int64, page, size int32) (*pb.OpsFaultList, error) {
	out := &pb.OpsFaultList{}
	if err := o.Tx.QueryRowContext(ctx, "SELECT count(*) FROM device.fault WHERE device_id=$1", id).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := o.Tx.QueryContext(ctx, "SELECT "+faultColumns+" FROM device.fault WHERE device_id=$1 ORDER BY created_at DESC,id DESC LIMIT $2 OFFSET $3", id, size, int64(page-1)*int64(size))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		f, err := readFault(rows)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, f)
	}
	return out, rows.Err()
}

// Fault 先核对故障归属，再返回私有文件编号和按时间排序的处理记录。
func (o Operations) Fault(ctx context.Context, id, fault int64) (*pb.OpsFaultDetail, error) {
	f, err := readFault(o.Tx.QueryRowContext(ctx, "SELECT "+faultColumns+" FROM device.fault WHERE id=$1 AND device_id=$2", fault, id))
	if err != nil {
		return nil, err
	}
	out := &pb.OpsFaultDetail{Fault: f}
	rows, err := o.Tx.QueryContext(ctx, "SELECT file_id FROM device.fault_attachment WHERE fault_id=$1 ORDER BY id", fault)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var file int64
		if err = rows.Scan(&file); err != nil {
			return nil, err
		}
		out.FileIds = append(out.FileIds, file)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	records, err := o.Tx.QueryContext(ctx, "SELECT id,detail,created_at FROM device.repair_record WHERE fault_id=$1 ORDER BY created_at,id", fault)
	if err != nil {
		return nil, err
	}
	defer records.Close()
	for records.Next() {
		item := &pb.OpsRepair{}
		var created time.Time
		if err = records.Scan(&item.Id, &item.Detail, &created); err != nil {
			return nil, err
		}
		item.CreatedAtMs = created.UnixMilli()
		out.Repairs = append(out.Repairs, item)
	}
	return out, records.Err()
}
