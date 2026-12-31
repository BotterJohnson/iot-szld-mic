package errtrace

// 网关原因只使用静态名称，禁止拼接请求值或原始错误。
const (
	// GatewayBadRequest 表示请求参数不符合契约。
	GatewayBadRequest Reason = "gateway_bad_request"
	// GatewayUnauthorized 表示未通过身份核验。
	GatewayUnauthorized Reason = "gateway_unauthorized"
	// GatewayForbidden 表示操作权限不足。
	GatewayForbidden Reason = "gateway_forbidden"
	// GatewayNotFound 表示未找到资源。
	GatewayNotFound Reason = "gateway_not_found"
	// GatewayConflict 表示业务状态冲突。
	GatewayConflict Reason = "gateway_conflict"
	// GatewayTooLarge 表示请求体超限。
	GatewayTooLarge Reason = "gateway_too_large"
	// GatewayLimited 表示请求限流。
	GatewayLimited Reason = "gateway_limited"
	// GatewayUnavailable 表示依赖不可用。
	GatewayUnavailable Reason = "gateway_unavailable"
	// GatewayTimeout 表示下游超时。
	GatewayTimeout Reason = "gateway_timeout"
	// GatewayInternal 表示未分类的内部错误。
	GatewayInternal Reason = "gateway_internal"
	// GatewayPanic 表示 HTTP 处理异常。
	GatewayPanic Reason = "gateway_panic"
	// GatewayAvatarMultipart 表示头像请求缺少有效的文件表单边界。
	GatewayAvatarMultipart Reason = "gateway_avatar_multipart"
	// GatewayAvatarMalformed 表示文件表单解析失败或内容不完整。
	GatewayAvatarMalformed Reason = "gateway_avatar_malformed"
	// GatewayAvatarField 表示上传字段或文件头无效。
	GatewayAvatarField Reason = "gateway_avatar_field"
	// GatewayAvatarMultiple 表示除单张头像外还有其他表单项。
	GatewayAvatarMultiple Reason = "gateway_avatar_multiple"
	// GatewayAvatarEmpty 表示头像文件为空。
	GatewayAvatarEmpty Reason = "gateway_avatar_empty"
	// GatewayAvatarSize 表示头像超过文件大小上限。
	GatewayAvatarSize Reason = "gateway_avatar_size"
	// GatewayAvatarFormat 表示头像文件头不属于允许的格式。
	GatewayAvatarFormat Reason = "gateway_avatar_format"
	// GatewayAvatarStorageReply 表示存储服务的头像回包无效。
	GatewayAvatarStorageReply Reason = "gateway_avatar_storage_reply"
	// GatewayAvatarIdentityReply 表示身份服务的头像回包无效。
	GatewayAvatarIdentityReply Reason = "gateway_avatar_identity_reply"
)

// gatewayReason 仅允许网关定义的诊断原因。
func gatewayReason(reason Reason) bool {
	switch reason {
	case GatewayBadRequest, GatewayUnauthorized, GatewayForbidden, GatewayNotFound,
		GatewayConflict, GatewayTooLarge, GatewayLimited, GatewayUnavailable,
		GatewayTimeout, GatewayInternal, GatewayPanic, GatewayAvatarMultipart,
		GatewayAvatarMalformed, GatewayAvatarField, GatewayAvatarMultiple, GatewayAvatarEmpty,
		GatewayAvatarSize, GatewayAvatarFormat, GatewayAvatarStorageReply, GatewayAvatarIdentityReply:
		return true
	}
	return false
}
