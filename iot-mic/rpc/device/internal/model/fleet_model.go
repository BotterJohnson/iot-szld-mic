package model

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Fleet 使档案、能力、分组与生命周期在调用方的同一事务内变更。
type Fleet struct {
	Tx *sql.Tx
}

// 以下业务错误只描述失败分支，不携带主键、输入原文或数据库细节。
var (
	fleetBad      = status.Error(codes.InvalidArgument, "设备档案参数不合法")
	fleetDenied   = status.Error(codes.PermissionDenied, "设备档案授权不足")
	fleetMissing  = status.Error(codes.NotFound, "目标不存在")
	fleetMismatch = status.Error(codes.FailedPrecondition, "档案状态不满足操作要求")
	fleetNumber   = status.Error(codes.AlreadyExists, "设备编号冲突")
	fleetSerial   = status.Error(codes.AlreadyExists, "设备序列号冲突")
)

// fleetText 按字符数限制输入，拒绝控制字符和非法 UTF-8。
func fleetText(s string, max int) bool {
	return s != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= max && strings.IndexFunc(s, unicode.IsControl) < 0
}

// fleetID 标识和操作范围必须同时有效，范围外设备与不存在统一处理。
func fleetID(a *pb.DeviceAccess, id *int64) error {
	if id == nil {
		return fleetBad
	}
	if !CanAccess(a, *id) {
		return fleetMissing
	}
	return nil
}

// lockConfig 变更能力来源或型号归属之前，串行核验预览快照。普通设备读写无需此锁。
func (f Fleet) lockConfig(ctx context.Context) error {
	_, err := f.Tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(51005,8)")
	return err
}

// requireModel 在新关联前锁定并检查型号与产品，停用不妨碍既有历史记录读取。
func (f Fleet) requireModel(ctx context.Context, model *int64) error {
	if model == nil {
		return nil
	}
	var valid bool
	err := f.Tx.QueryRowContext(ctx, `SELECT true FROM device.device_model m JOIN device.device_product p
 ON p.id=m.product_id WHERE m.id=$1 AND m.enabled AND p.enabled FOR SHARE OF m,p`, *model).Scan(&valid)
	if errors.Is(err, sql.ErrNoRows) {
		return fleetMismatch
	}
	return err
}

// lockDevice 串行化同一台设备的档案改动和生命周期事件。
func (f Fleet) lockDevice(ctx context.Context, id int64) (*int64, string, error) {
	var model *int64
	var state string
	err := f.Tx.QueryRowContext(ctx, "SELECT model_id,status FROM device.device WHERE id=$1 FOR UPDATE", id).Scan(&model, &state)
	if errors.Is(err, sql.ErrNoRows) {
		err = fleetMissing
	}
	return model, state, err
}

// fleetPatch 使用固定列名区分未提交和清空，禁止直接拼接客户端字段。
type fleetPatch struct {
	fields []string
	values []any
}

// newFleetPatch 规范化编号和 SN，保留前导零，空 SN 和可选属性落库为 NULL。
func newFleetPatch(v *pb.FleetFields, create bool) (fleetPatch, error) {
	var patch fleetPatch
	if v == nil || v.ModelId != nil && v.ClearModel {
		return patch, fleetBad
	}
	for _, item := range []struct {
		field    string
		value    *string
		limit    int
		required bool
	}{
		{"device_no", v.DeviceNo, 256, true}, {"sn", v.Sn, 256, false}, {"name", v.Name, 128, true},
		{"client_type", v.ClientType, 128, false}, {"language_code", v.LanguageCode, 64, false},
		{"bluetooth_mac", v.BluetoothMac, 128, false}, {"sensor_mac", v.SensorMac, 128, false}, {"iccid", v.Iccid, 128, false},
	} {
		if item.value == nil {
			if create && item.required {
				return patch, fleetBad
			}
			continue
		}
		s := strings.TrimSpace(*item.value)
		if item.required && s == "" || s != "" && !fleetText(s, item.limit) {
			return patch, fleetBad
		}
		patch.fields = append(patch.fields, item.field)
		if s == "" {
			patch.values = append(patch.values, nil)
		} else {
			patch.values = append(patch.values, s)
		}
	}
	if v.ModelId != nil || v.ClearModel {
		patch.fields = append(patch.fields, "model_id")
		patch.values = append(patch.values, v.ModelId)
	}
	if len(patch.fields) == 0 {
		return patch, fleetBad
	}
	return patch, nil
}

// checkIdentifiers 在导入时区分通信编号冲突与 SN 冲突，唯一索引继续兜底并发写入。
func (f Fleet) checkIdentifiers(ctx context.Context, p fleetPatch, id *int64) error {
	for i, field := range p.fields {
		if (field != "device_no" && field != "sn") || p.values[i] == nil {
			continue
		}
		var found bool
		if err := f.Tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM device.device WHERE lower("+field+")=lower($1) AND id IS DISTINCT FROM $2::bigint)", p.values[i], id).Scan(&found); err != nil {
			return err
		}
		if found {
			if field == "sn" {
				return fleetSerial
			}
			return fleetNumber
		}
	}
	return nil
}

// CreateFleetDevice 仅全设备角色可建档，初始状态和建档事件在同一事务落库。
func (f Fleet) CreateFleetDevice(ctx context.Context, in *pb.FleetCreateRequest) (*pb.FleetResult, error) {
	patch, err := newFleetPatch(in.Fields, true)
	if err != nil {
		return nil, err
	}
	if !CanCreate(in.Access, patch.fields...) {
		return nil, fleetDenied
	}
	if in.Fields.ModelId != nil {
		if err = f.lockConfig(ctx); err != nil {
			return nil, err
		}
		if err = f.requireModel(ctx, in.Fields.ModelId); err != nil {
			return nil, err
		}
	}
	if err = f.checkIdentifiers(ctx, patch, nil); err != nil {
		return nil, err
	}
	id := idgen.Device()
	placeholders := make([]string, len(patch.fields))
	for i := range placeholders {
		placeholders[i] = "$" + strconv.Itoa(i+2)
	}
	query := "INSERT INTO device.device(id," + strings.Join(patch.fields, ",") + ") VALUES($1," + strings.Join(placeholders, ",") + ")"
	if _, err = f.Tx.ExecContext(ctx, query, append([]any{id}, patch.values...)...); err != nil {
		return nil, err
	}
	if _, err = f.Tx.ExecContext(ctx, `INSERT INTO device.device_lifecycle_log
 (id,device_id,event_id,to_status,operator_id,reason,occurred_at)
 VALUES ($1,$2,$3,'inactive',$4,'设备建档',clock_timestamp())`, idgen.Device(), id, "create-"+strconv.FormatInt(id, 10), in.Access.ActorId); err != nil {
		return nil, err
	}
	return &pb.FleetResult{Id: id, ChangedFields: patch.fields}, nil
}

// fleetImportReason 仅将可归因到本行的错误转成稳定代码，数据库故障应整批回滚。
func fleetImportReason(err error) string {
	switch err {
	case fleetBad:
		return "invalid"
	case fleetDenied:
		return "forbidden"
	case fleetMismatch:
		return "model_unavailable"
	case fleetNumber:
		return "duplicate_device_no"
	case fleetSerial:
		return "duplicate_sn"
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return "duplicate_identifier"
	}
	return ""
}

// ImportFleetDevices 每行一个保存点，冲突回滚本行，成功行继续参与同批去重。
func (f Fleet) ImportFleetDevices(ctx context.Context, in *pb.FleetImportRequest) (*pb.FleetImportData, error) {
	if len(in.Rows) == 0 || len(in.Rows) > 200 {
		return nil, fleetBad
	}
	if !CanCreate(in.Access) {
		return nil, fleetDenied
	}
	out := &pb.FleetImportData{}
	for i, entry := range in.Rows {
		if _, err := f.Tx.ExecContext(ctx, "SAVEPOINT fleet_row"); err != nil {
			return nil, err
		}
		row := &pb.FleetImportRow{Row: int32(i + 1)}
		result, err := f.CreateFleetDevice(ctx, &pb.FleetCreateRequest{Access: in.Access, Fields: entry})
		if err != nil {
			reason := fleetImportReason(err)
			if reason == "" {
				return nil, err
			}
			if _, err = f.Tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT fleet_row"); err != nil {
				return nil, err
			}
			row.Error = &reason
		} else {
			row.Id = &result.Id
		}
		if _, err = f.Tx.ExecContext(ctx, "RELEASE SAVEPOINT fleet_row"); err != nil {
			return nil, err
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// UpdateFleetDevice 一次修改须由同一角色覆盖全部字段。换型号时锁内重算配置差异并比对确认值。
func (f Fleet) UpdateFleetDevice(ctx context.Context, in *pb.FleetUpdateRequest) (*pb.FleetResult, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	patch, err := newFleetPatch(in.Fields, false)
	if err != nil {
		return nil, err
	}
	id := *in.Id
	if !CanWrite(in.Access, id, patch.fields...) {
		return nil, fleetDenied
	}
	move := slices.Contains(patch.fields, "model_id")
	if move {
		if err = f.lockConfig(ctx); err != nil {
			return nil, err
		}
	}
	previous, _, err := f.lockDevice(ctx, id)
	if err != nil {
		return nil, err
	}
	target := in.Fields.ModelId
	if move && !sameFleetID(previous, target) {
		preview, err := f.previewModel(ctx, in.Access.ActorId, id, previous, target)
		if err != nil {
			return nil, err
		}
		if in.GetConfirmation() != preview.Confirmation {
			return nil, fleetMismatch
		}
	}
	if err = f.checkIdentifiers(ctx, patch, &id); err != nil {
		return nil, err
	}
	var sets, tests []string
	for i, field := range patch.fields {
		param := "$" + strconv.Itoa(i+2)
		sets = append(sets, field+"="+param)
		tests = append(tests, "CASE WHEN prior."+field+" IS DISTINCT FROM "+param+" THEN '"+field+"'::text END")
	}
	// 从同一行旧值计算审计差异，相同提交不更新 updated_at。
	query := `WITH prior AS (SELECT * FROM device.device WHERE id=$1), diff AS (
 SELECT array_remove(ARRAY[` + strings.Join(tests, ",") + `],NULL) AS fields FROM prior
 ), saved AS (UPDATE device.device SET ` + strings.Join(sets, ",") + `,updated_at=clock_timestamp()
 FROM diff WHERE id=$1 AND cardinality(diff.fields)>0 RETURNING id)
 SELECT fields FROM diff`
	var changed []string
	if err = f.Tx.QueryRowContext(ctx, query, append([]any{id}, patch.values...)...).Scan(&changed); err != nil {
		return nil, err
	}
	return &pb.FleetResult{Id: id, ChangedFields: changed}, nil
}
