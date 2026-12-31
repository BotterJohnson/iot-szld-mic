// Package preview 处理权限预览参数和同一角色的授权判定。
package preview

import (
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/devicepolicy"
)

// Validate 限定设备动作的参数形态，字段目录另由设备服务核验。系统动作无需设备范围。
func Validate(client, action string, deviceID *int64, writeFields []string) bool {
	resource, operation, ok := strings.Cut(action, ".")
	if (client != "web" && client != "mini") || !ok || resource == "" || operation == "" ||
		strings.TrimSpace(action) != action || utf8.RuneCountInString(action) > 128 || strings.ContainsRune(action, 0) {
		return false
	}
	if devicepolicy.System(action) {
		return client == "web" && deviceID == nil && len(writeFields) == 0
	}
	switch action {
	case "device.read", "firmware.upgrade":
		return deviceID != nil && len(writeFields) == 0
	case "device.update", "device.create", "device.import":
		if (action == "device.update") != (deviceID != nil) || (client != "web" && action != "device.update") || len(writeFields) == 0 {
			return false
		}
		seen := make(map[string]bool, len(writeFields))
		for _, field := range writeFields {
			if client == "mini" && field != "name" && field != "is_wifi_config" {
				return false
			}
			if field == "" || seen[field] || strings.TrimSpace(field) != field || utf8.RuneCountInString(field) > 64 || strings.ContainsRune(field, 0) {
				return false
			}
			seen[field] = true
		}
		return true
	default:
		if devicepolicy.Scoped(action) {
			return client == "web" && deviceID != nil && len(writeFields) == 0
		}
		if strings.HasPrefix(resource, "platform_") {
			return false
		}
		switch resource {
		case "device_catalog", "device_telemetry", "device_command", "device_fault", "location_policy", "location", "ota",
			"rhythm", "rhythm_legacy", "rhythm_media", "rhythm_device":
			return false
		}
		return resource != "device" && resource != "firmware" && deviceID == nil && len(writeFields) == 0
	}
}
