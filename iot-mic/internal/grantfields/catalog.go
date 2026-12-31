// Package grantfields 提供设备服务和身份服务共用的授权字段目录。
package grantfields

// Field 描述可授予的设备字段，写权限同时包含读权限。
type Field struct {
	Code     string
	Name     string
	Writable bool
}

// All 返回独立目录，调用方不能通过修改结果改变下一次权限判定。
func All() []Field {
	return []Field{
		{Code: "device_no", Name: "通信编号", Writable: true},
		{Code: "sn", Name: "序列号", Writable: true},
		{Code: "model_id", Name: "设备型号", Writable: true},
		{Code: "client_type", Name: "客户端类型", Writable: true},
		{Code: "language_code", Name: "语言", Writable: true},
		{Code: "bluetooth_mac", Name: "蓝牙地址", Writable: true},
		{Code: "sensor_mac", Name: "检测带地址", Writable: true},
		{Code: "iccid", Name: "通信卡编号", Writable: true},
		{Code: "hardware_code", Name: "实报硬件码"},
		{Code: "running_state", Name: "运行状态与使用记录"},
		{Code: "name", Name: "设备名称", Writable: true},
		{Code: "status", Name: "生命周期状态"},
		{Code: "is_wifi_config", Name: "Wi-Fi 配网开关", Writable: true},
		{Code: "firmware_version", Name: "上报固件版本"},
		{Code: "last_heartbeat_at", Name: "最后心跳时间"},
	}
}

// Allowed 严格校验新提交的字段编码和读写请求，未知字段一律拒绝。
func Allowed(code string, write bool) bool {
	for _, field := range All() {
		if field.Code == code {
			return !write || field.Writable
		}
	}
	return false
}

// Canonical 只用于读取存量授权，按 V2 迁移脚本映射通信编号和上报版本。
func Canonical(code string) string {
	switch code {
	case "macno":
		return "device_no"
	case "version":
		return "firmware_version"
	default:
		return code
	}
}
