package model

import (
	"context"
	"database/sql"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GrantDB 为设备和目录查询及带 RETURNING 的目录写入提供连接池或同一测试事务。
type GrantDB interface {
	// QueryContext 查询设备或目录列表和总数。
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	// QueryRowContext 核验主键、读取设备快照或取回目录变更结果。
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// GrantDevices 封装按授权范围过滤的设备只读查询。
type GrantDevices struct {
	DB GrantDB
}

// ContainsAll 批量核验在档设备，不因设备停用或未激活而误判注销。
func (m GrantDevices) ContainsAll(ctx context.Context, ids []int64) (bool, error) {
	var valid bool
	err := m.DB.QueryRowContext(ctx, `SELECT NOT EXISTS (
		SELECT FROM unnest($1::bigint[]) AS target(id)
		WHERE NOT EXISTS (SELECT FROM device.device d WHERE d.id = target.id)
	)`, ids).Scan(&valid)
	return valid, err
}

// deviceSet 表示动作或单个字段可见的设备集合。
type deviceSet struct {
	all bool
	ids []int64
}

// include 只合并授予同一字段的角色所覆盖的范围。
func (s *deviceSet) include(scope *pb.GrantDeviceScope) {
	if scope.GetAll() {
		s.all, s.ids = true, nil
	} else if !s.all {
		s.ids = append(s.ids, scope.GetDeviceIds()...)
	}
}

// Search 保持授权候选项按可读编号、SN 和名称搜索。
func (m GrantDevices) Search(ctx context.Context, req *pb.SearchGrantDevicesRequest) (*pb.SearchGrantDevicesResponse, error) {
	page, err := m.search(ctx, req.Scopes, req.Keyword, req.Page, req.PageSize, true)
	if err != nil {
		return nil, err
	}
	return &pb.SearchGrantDevicesResponse{Total: page.Total, Items: page.Items}, nil
}

// List 在设备中心只允许按可读的通信编号和 SN 匹配，名称仅用于展示。
func (m GrantDevices) List(ctx context.Context, req *pb.ListDevicesRequest) (*pb.ListDevicesResponse, error) {
	return m.search(ctx, req.Scopes, strings.TrimSpace(req.Keyword), req.Page, req.PageSize, false)
}

// search 先按字段收集范围，再仅用可读值搜索，避免通过总数推断隐藏内容。
func (m GrantDevices) search(ctx context.Context, scopes []*pb.GrantDeviceScope, keyword string, page, pageSize int32, matchName bool) (*pb.ListDevicesResponse, error) {
	var devices, numbers, serials, names deviceSet
	for _, scope := range scopes {
		devices.include(scope)
		for _, code := range scope.GetReadableFields() {
			switch grantfields.Canonical(code) {
			case "device_no":
				numbers.include(scope)
			case "sn":
				serials.include(scope)
			case "name":
				names.include(scope)
			}
		}
	}
	reply := &pb.ListDevicesResponse{}
	if !devices.all && len(devices.ids) == 0 {
		return reply, nil
	}
	// 同一条查询保证总数和分页使用同一快照，末页之后的空页仍返回总数。
	const query = `WITH visible AS (
		SELECT id,
			CASE WHEN $3 OR id=ANY($4::bigint[]) THEN device_no END AS device_no,
			CASE WHEN $5 OR id=ANY($6::bigint[]) THEN sn END AS sn,
			CASE WHEN $7 OR id=ANY($8::bigint[]) THEN name END AS name
		FROM device.device WHERE $1 OR id=ANY($2::bigint[])
	), matched AS (
		SELECT * FROM visible WHERE $9::text=''
			OR strpos(lower(device_no),lower($9)) > 0
			OR strpos(lower(sn),lower($9)) > 0
			OR ($12::boolean AND strpos(lower(name),lower($9)) > 0)
	)
	SELECT totals.n, p.id, p.device_no, p.sn, p.name
	FROM (SELECT count(*) AS n FROM matched) totals
	LEFT JOIN (SELECT * FROM matched ORDER BY id LIMIT $10 OFFSET $11) p ON true
	ORDER BY p.id`
	offset := int64(page-1) * int64(pageSize)
	rows, err := m.DB.QueryContext(ctx, query, devices.all, devices.ids, numbers.all, numbers.ids,
		serials.all, serials.ids, names.all, names.ids, keyword, pageSize, offset, matchName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id sql.NullInt64
		item := &pb.GrantDevice{}
		if err := rows.Scan(&reply.Total, &id, &item.DeviceNo, &item.Sn, &item.Name); err != nil {
			return nil, err
		}
		if id.Valid {
			item.Id = id.Int64
			reply.Items = append(reply.Items, item)
		}
	}
	return reply, rows.Err()
}
