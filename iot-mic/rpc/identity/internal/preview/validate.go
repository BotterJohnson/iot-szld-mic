// Package preview 处理权限预览参数和同一角色的授权判定。
package preview

import (
	"strings"
	"unicode/utf8"
)

// Validate 限定设备动作的参数形态，字段目录另由设备服务核验。系统动作无需设备范围。
func Validate(client, action string, deviceID *int64, writeFields []string) bool {
	resource, operation, ok := strings.Cut(action, ".")
	if (client != "web" && client != "mini") || !ok || resource == "" || operation == "" ||
		strings.TrimSpace(action) != action || utf8.RuneCountInString(action) > 128 || strings.ContainsRune(action, 0) {
		return false
	}
	// 产品目录仅在 Web 管理端维护，目录读写都不针对单台设备。
	if resource == "device_catalog" {
		return client == "web" && (operation == "read" || operation == "write") && deviceID == nil && len(writeFields) == 0
	}
	switch action {
	case "device.read", "firmware.upgrade":
		return deviceID != nil && len(writeFields) == 0
	case "device.update":
		if deviceID == nil || len(writeFields) == 0 {
			return false
		}
		seen := make(map[string]bool, len(writeFields))
		for _, field := range writeFields {
			if field == "" || seen[field] || strings.TrimSpace(field) != field || utf8.RuneCountInString(field) > 64 || strings.ContainsRune(field, 0) {
				return false
			}
			seen[field] = true
		}
		return true
	default:
		return resource != "device" && resource != "firmware" && deviceID == nil && len(writeFields) == 0
	}
}
