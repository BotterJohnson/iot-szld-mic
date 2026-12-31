package model

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"slices"
	"strconv"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/skip2/go-qrcode"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// 查询、详情、扫码和导出共用同一份列目录。列名固定，不来自外部输入。
var fleetColumns = []string{"device_no", "sn", "name", "model_id", "client_type", "language_code", "bluetooth_mac", "sensor_mac", "iccid", "status"}

// fleetProjection 在筛选前按设备逐字段隐藏不可读列，防止借条件和总数推断字段。
func fleetProjection(a *pb.DeviceAccess, args []any) (string, []any) {
	columns := []string{"id"}
	for _, field := range fleetColumns {
		var readable deviceSet
		for _, role := range a.GetScopes() {
			if role == nil {
				continue
			}
			if fleetRoleReads(role, field) {
				readable.include(role)
			}
			if readable.all {
				break
			}
		}
		if readable.all {
			columns = append(columns, field)
			continue
		}
		args = append(args, readable.ids)
		columns = append(columns, "CASE WHEN id=ANY($"+strconv.Itoa(len(args))+"::bigint[]) THEN "+field+" END AS "+field)
	}
	return "SELECT " + strings.Join(columns, ",") + " FROM device.device WHERE ($1 OR id=ANY($2::bigint[]))", args
}

// fleetRoleReads 只在同一角色内判断读写字段，写入同时允许读取。
func fleetRoleReads(role *pb.GrantDeviceScope, field string) bool {
	return slices.Contains(role.ReadableFields, field) || slices.Contains(role.WritableFields, field)
}

// findFleet 支持按主键、精确扫码、条件列表三种内部查询。分页总数与结果使用同一快照。
func (f Fleet) findFleet(ctx context.Context, req *pb.FleetSearchRequest, id *int64, exact, field string) (*pb.FleetPage, error) {
	page, size := req.GetPage(), req.GetPageSize()
	if req.Page == nil {
		page = 1
	}
	if req.PageSize == nil {
		size = 20
	}
	keyword, state := strings.TrimSpace(req.GetKeyword()), req.GetStatus()
	if page < 1 || size < 1 || size > 100 || len(req.GroupIds) > 200 || keyword != "" && !fleetText(keyword, 256) ||
		req.Status != nil && state != "inactive" && state != "enabled" && state != "disabled" {
		return nil, fleetBad
	}
	out := &pb.FleetPage{}
	all, ids := VisibleIDs(req.Access)
	if !all && len(ids) == 0 {
		return out, nil
	}
	// $1 到 $13 为固定筛选、授权和分页参数，后续动态参数只承载各列可读设备范围。
	args := []any{all, ids, id, keyword, state, req.ModelId, req.GroupIds, req.GetIncludeChildren(),
		exact, field, size, int64(page-1) * int64(size), len(req.GroupIds) > 0}
	projection, args := fleetProjection(req.Access, args)
	query := `WITH RECURSIVE visible AS (` + projection + `),
 selected(id) AS (
  SELECT id FROM device.device_group WHERE id=ANY($7::bigint[])
  UNION SELECT g.id FROM device.device_group g JOIN selected s ON s.id=g.parent_id WHERE $8
 ), matched AS (
  SELECT v.* FROM visible v
  WHERE ($3::bigint IS NULL OR id=$3)
    AND ($4::text='' OR strpos(lower(device_no),lower($4))>0 OR strpos(lower(sn),lower($4))>0)
    AND ($5::text='' OR status=$5)
    AND ($6::bigint IS NULL OR model_id=$6)
    AND (NOT $13 OR EXISTS (SELECT FROM device.device_group_member gm JOIN selected s ON gm.group_id=s.id WHERE gm.device_id=v.id))
    AND ($9::text='' OR ($10::text<>'sn' AND lower(device_no)=lower($9))
         OR ($10<>'device_no' AND lower(sn)=lower($9)))
 )
 SELECT total,p.* FROM (SELECT count(*) AS total FROM matched) t
 LEFT JOIN (SELECT * FROM matched ORDER BY id LIMIT $11 OFFSET $12) p ON true ORDER BY p.id`
	rows, err := f.Tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item := &pb.FleetDevice{}
		var key sql.NullInt64
		if err = rows.Scan(&out.Total, &key, &item.DeviceNo, &item.Sn, &item.Name, &item.ModelId, &item.ClientType, &item.LanguageCode, &item.BluetoothMac, &item.SensorMac, &item.Iccid, &item.Status); err != nil {
			return nil, err
		}
		if key.Valid {
			item.Id = key.Int64
			out.Items = append(out.Items, item)
		}
	}
	return out, rows.Err()
}

// SearchFleetDevices 在当前动作覆盖的设备中组合查询，显式指定才包含子组。
func (f Fleet) SearchFleetDevices(ctx context.Context, in *pb.FleetSearchRequest) (*pb.FleetPage, error) {
	return f.findFleet(ctx, in, nil, "", "")
}

// GetFleetDevice 按主键返回已脱敏的档案。
func (f Fleet) GetFleetDevice(ctx context.Context, in *pb.FleetTargetRequest) (*pb.FleetDevice, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	page, err := f.findFleet(ctx, &pb.FleetSearchRequest{Access: in.Access}, in.Id, "", "")
	if err != nil {
		return nil, err
	}
	if len(page.Items) != 1 {
		return nil, fleetMissing
	}
	return page.Items[0], nil
}

// GetFleetCode 只编码本次获准读取的标识，类型前缀避免 SN 与编号跨列重名时串机。
func (f Fleet) GetFleetCode(ctx context.Context, in *pb.FleetCodeRequest) (*pb.FleetCode, error) {
	if in.Field != "sn" && in.Field != "device_no" {
		return nil, fleetBad
	}
	row, err := f.GetFleetDevice(ctx, &pb.FleetTargetRequest{Access: in.Access, Id: in.Id})
	if err != nil {
		return nil, err
	}
	if !CanRead(in.Access, row.Id, in.Field) {
		return nil, fleetDenied
	}
	code := row.GetSn()
	if in.Field == "device_no" {
		code = row.GetDeviceNo()
	}
	if code == "" {
		return nil, fleetMismatch
	}
	payload := "fleet:v1:" + in.Field + ":" + code
	png, err := qrcode.Encode(payload, qrcode.Medium, -4)
	if err != nil {
		return nil, fleetMismatch
	}
	return &pb.FleetCode{Payload: payload, PngBase64: base64.StdEncoding.EncodeToString(png)}, nil
}

// ScanFleetCode 兼容旧裸编号或 SN，跨列命中多个可见设备时拒绝猜测。
func (f Fleet) ScanFleetCode(ctx context.Context, in *pb.FleetScanRequest) (*pb.FleetDevice, error) {
	exact, field := strings.TrimSpace(in.Payload), ""
	if body, ok := strings.CutPrefix(exact, "fleet:v1:"); ok {
		field, exact, ok = strings.Cut(body, ":")
		if !ok || field != "sn" && field != "device_no" {
			return nil, fleetBad
		}
	}
	if !fleetText(exact, 256) {
		return nil, fleetBad
	}
	page, err := f.findFleet(ctx, &pb.FleetSearchRequest{Access: in.Access}, nil, exact, field)
	if err != nil {
		return nil, err
	}
	if page.Total != 1 || len(page.Items) != 1 {
		return nil, fleetMissing
	}
	return page.Items[0], nil
}

// csvText 保护前导零和长主键，避免电子表格把以运算符起始的值解释成公式。
func csvText(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if strings.ContainsAny(trimmed[:1], "=+-@") || trimmed[0] == '0' || len(trimmed) >= 16 && trimmed[0] >= '1' && trimmed[0] <= '9' {
		return "'" + value
	}
	return value
}

// ExportFleetDevices 按导出授权独立查询当前页，隐藏列不填值，不接受客户端回传的设备结果。
func (f Fleet) ExportFleetDevices(ctx context.Context, in *pb.FleetSearchRequest) (*pb.FleetExportData, error) {
	page, err := f.findFleet(ctx, in, nil, "", "")
	if err != nil {
		return nil, err
	}
	var data strings.Builder
	csvOut := csv.NewWriter(&data)
	if err = csvOut.Write(append([]string{"id"}, fleetColumns...)); err != nil {
		return nil, err
	}
	for _, item := range page.Items {
		model := ""
		if item.ModelId != nil {
			model = strconv.FormatInt(*item.ModelId, 10)
		}
		row := []string{strconv.FormatInt(item.Id, 10), item.GetDeviceNo(), item.GetSn(), item.GetName(), model, item.GetClientType(), item.GetLanguageCode(), item.GetBluetoothMac(), item.GetSensorMac(), item.GetIccid(), item.GetStatus()}
		for i := range row {
			row[i] = csvText(row[i])
		}
		if err = csvOut.Write(row); err != nil {
			return nil, err
		}
	}
	csvOut.Flush()
	if err = csvOut.Error(); err != nil {
		return nil, err
	}
	if data.Len() > 3<<20 {
		return nil, status.Error(codes.InvalidArgument, "请缩小导出分页")
	}
	return &pb.FleetExportData{Total: page.Total, Csv: data.String()}, nil
}
