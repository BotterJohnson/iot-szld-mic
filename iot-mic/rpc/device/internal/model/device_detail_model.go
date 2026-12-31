package model

import (
	"context"
	"database/sql"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// Detail 仅合并含目标设备的角色字段。范围外和设备未建档使用同一结果。
func (m GrantDevices) Detail(ctx context.Context, req *pb.GetDeviceRequest) (*pb.DeviceDetail, error) {
	var visible, number, serial, name bool
	item := &pb.DeviceDetail{Id: req.GetId()}
	for _, scope := range req.GetScopes() {
		if !scope.GetAll() && !slices.Contains(scope.GetDeviceIds(), item.Id) {
			continue
		}
		visible = true
		for _, field := range scope.GetReadableFields() {
			switch grantfields.Canonical(field) {
			case "device_no":
				number = true
			case "sn":
				serial = true
			case "name":
				name = true
			case "last_heartbeat_at":
				item.CanReadHeartbeat = true
			case "firmware_version":
				item.CanReadFirmware = true
			}
		}
	}
	if !visible {
		return nil, sql.ErrNoRows
	}

	// 用左连接保留未上报设备，逐字段在数据库隐藏不可读值。最近任意上报不能替代心跳。
	const query = `SELECT CASE WHEN $2 THEN d.device_no END,
        CASE WHEN $3 THEN d.sn END,
        CASE WHEN $4 THEN d.name END,
        CASE WHEN $5 THEN s.last_heartbeat_at END,
        CASE WHEN $6 THEN s.firmware_version END
        FROM device.device d
        LEFT JOIN device.device_state s ON s.device_id=d.id
        WHERE d.id=$1`
	var heartbeat sql.NullTime
	err := m.DB.QueryRowContext(ctx, query, item.Id, number, serial, name, item.CanReadHeartbeat, item.CanReadFirmware).
		Scan(&item.DeviceNo, &item.Sn, &item.Name, &heartbeat, &item.FirmwareVersion)
	if err != nil {
		return nil, err
	}
	if heartbeat.Valid {
		seconds := heartbeat.Time.Unix()
		item.LastHeartbeatAt = &seconds
	}
	return item, nil
}
