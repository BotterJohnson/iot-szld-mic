package fleet

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// textID 将设备和关联项主键原样传给浏览器，避免浮点精度损失。
func textID(id int64) string { return strconv.FormatInt(id, 10) }

// optionalID 区分缺少关联与历史零值。
func optionalID(id *int64) *string {
	if id == nil {
		return nil
	}
	s := textID(*id)
	return &s
}

// relation 关联字段须显式传值，空字符串表示解除或根组。
func relation(value *string) (*int64, error) {
	if value == nil {
		return nil, status.ErrBadRequest
	}
	if *value == "" {
		return nil, nil
	}
	id, err := request.ParseID(*value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// fields 只传递实际提交的档案字段，空型号与未修改型号分别编码。
func fields(item types.FleetFields) (*device.FleetFields, error) {
	out := &device.FleetFields{DeviceNo: item.DeviceNo, Sn: item.Sn, Name: item.Name, ClientType: item.ClientType, LanguageCode: item.LanguageCode, BluetoothMac: item.BluetoothMac, SensorMac: item.SensorMac, Iccid: item.Iccid}
	if item.ModelId != nil {
		id, err := relation(item.ModelId)
		if err != nil {
			return nil, err
		}
		out.ModelId, out.ClearModel = id, id == nil
	}
	return out, nil
}

// ids 按十进制逐个校验组主键，不接受舍入或自动跳过非法项。
func ids(values []string) ([]int64, error) {
	if len(values) > 200 {
		return nil, status.ErrBadRequest
	}
	out := make([]int64, 0, len(values))
	for _, raw := range values {
		id, err := request.ParseID(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// searchRequest 列表和导出共用筛选输入，授权由各自动作决定。
func searchRequest(access *device.DeviceAccess, item *types.FleetSearchRequest) (*device.FleetSearchRequest, error) {
	groups, err := ids(item.GroupIds)
	if err != nil {
		return nil, err
	}
	req := &device.FleetSearchRequest{Access: access, Keyword: item.Keyword, Status: item.Status, GroupIds: groups, IncludeChildren: item.IncludeChildren, Page: item.Page, PageSize: item.PageSize}
	if item.ModelId != nil {
		id, err := request.ParseID(*item.ModelId)
		if err != nil {
			return nil, err
		}
		req.ModelId = &id
	}
	return req, nil
}

// profile 原样保留服务端隐藏的列，避免把不可见字段替换成零值。
func profile(item *device.FleetDevice) types.FleetDevice {
	return types.FleetDevice{Id: textID(item.Id), DeviceNo: item.DeviceNo, Sn: item.Sn, Name: item.Name, ModelId: optionalID(item.ModelId), ClientType: item.ClientType, LanguageCode: item.LanguageCode, BluetoothMac: item.BluetoothMac, SensorMac: item.SensorMac, Iccid: item.Iccid, Status: item.Status}
}

// writeResult 只接受服务端确认的具体主键和允许用于审计的字段名。
func writeResult(ctx context.Context, expected string, reply *device.FleetResult) (types.FleetResult, error) {
	var out types.FleetResult
	if expected == "" && reply.Id <= 0 || expected != "" && textID(reply.Id) != expected {
		return out, status.ErrUnavailable
	}
	for _, field := range reply.ChangedFields {
		switch field {
		case "device_no", "sn", "name", "model_id", "client_type", "language_code", "bluetooth_mac", "sensor_mac", "iccid", "status",
			"code", "enabled", "model_capability", "capability_override", "parent_id", "group_ids":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: reply.ChangedFields})
	out.Id = textID(reply.Id)
	return out, nil
}

// importResult 检查导入行数、序号和允许的失败原因，审计只记录成功主键。
func importResult(ctx context.Context, count int, reply *device.FleetImportData) (types.FleetImportData, error) {
	var out types.FleetImportData
	if len(reply.Rows) != count {
		return out, status.ErrUnavailable
	}
	out.Rows = make([]types.FleetImportRow, 0, count)
	change := &identity.AdminChange{}
	for i, row := range reply.Rows {
		if row == nil || int(row.Row) != i+1 || (row.Id == nil) == (row.Error == nil) {
			return types.FleetImportData{}, status.ErrUnavailable
		}
		if row.Id != nil {
			if *row.Id <= 0 {
				return types.FleetImportData{}, status.ErrUnavailable
			}
			change.AddedIds = append(change.AddedIds, *row.Id)
		} else {
			switch *row.Error {
			case "invalid", "forbidden", "model_unavailable", "duplicate_device_no", "duplicate_sn", "duplicate_identifier":
			default:
				return types.FleetImportData{}, status.ErrUnavailable
			}
		}
		out.Rows = append(out.Rows, types.FleetImportRow{Row: row.Row, Id: optionalID(row.Id), Error: row.Error})
	}
	middleware.MarkAdminChange(ctx, change)
	return out, nil
}

// capabilityList 映射能力总开关、型号默认、覆盖和实际状态。
func capabilityList(reply *device.FleetCapabilities) (types.FleetCapabilities, error) {
	out := types.FleetCapabilities{Items: make([]types.FleetCapability, 0, len(reply.Items))}
	for _, item := range reply.Items {
		if item == nil {
			return types.FleetCapabilities{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.FleetCapability{Id: textID(item.Id), Code: item.Code, Name: item.Name, Enabled: item.Enabled, ModelDefault: item.ModelDefault, Override: item.Override, Reason: item.Reason, Effective: item.Effective})
	}
	return out, nil
}

// groupList 父级为空时保留根组语义。
func groupList(reply *device.FleetGroups) (types.FleetGroups, error) {
	out := types.FleetGroups{Items: make([]types.FleetGroup, 0, len(reply.Items))}
	for _, item := range reply.Items {
		if item == nil {
			return types.FleetGroups{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.FleetGroup{Id: textID(item.Id), Code: item.Code, Name: item.Name, ParentId: optionalID(item.ParentId), Enabled: item.Enabled})
	}
	return out, nil
}
