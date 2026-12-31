// Package devicepolicy 列出管理网关和身份服务共同支持的设备动作。
package devicepolicy

// Scoped 仅这些管理端动作可取得按角色分开的设备范围，不能借用目录管理权。
func Scoped(action string) bool {
	switch action {
	case "rhythm_device.read", "rhythm_device.send":
		return true
	case "device.read", "device.update", "device.create", "device.import", "device.export", "device.capability", "device.members", "device.activate", "device.status",
		"device_telemetry.read", "device_command.read", "device_command.send", "device_fault.read", "device_fault.report", "device_fault.repair",
		"location.read", "location.configure", "location.request", "location.review",
		"firmware.upgrade", "ota.read", "ota.configure", "ota.review":
		return true
	}
	return false
}

// System 全局管理动作不自动授予任何单机权限。
func System(action string) bool {
	switch action {
	case "platform_dict.read", "platform_dict.write", "platform_config.read",
		"platform_config.write", "platform_file.read", "platform_file.category",
		"platform_file.upload", "platform_file.download", "platform_file.delete",
		"platform_file.all", "platform_job.read", "platform_job.write",
		"platform_job.run", "platform_job_log.read", "platform_retention.manage",
		"platform_login.read", "platform_operation.read", "platform_monitor.read",
		"platform_notice.read", "platform_notice.write", "platform_notice.publish",
		"platform_inbox.read", "platform_inbox.mark":
		return true
	case "device_catalog.read", "device_catalog.write", "location_policy.read", "location_policy.write", "firmware.read", "firmware.write",
		"rhythm.read", "rhythm.write", "rhythm.publish", "rhythm.refresh",
		"rhythm_legacy.read", "rhythm_legacy.write", "rhythm_media.read", "rhythm_media.write":
		return true
	}
	return false
}
