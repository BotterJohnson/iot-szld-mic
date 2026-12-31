package errtrace

// 平台头像错误只描述校验和存储阶段，不包含用户输入或下游错误正文。
const (
	// AvatarTargetInvalid 表示入口或对象归属无效。
	AvatarTargetInvalid Reason = "avatar_target_invalid"
	// AvatarEmpty 表示图片为空。
	AvatarEmpty Reason = "avatar_empty"
	// AvatarBytesLimit 表示超过文件字节限制。
	AvatarBytesLimit Reason = "avatar_bytes_limit"
	// AvatarFormatUnsupported 表示无法识别格式或格式不受支持。
	AvatarFormatUnsupported Reason = "avatar_format_unsupported"
	// AvatarHeaderInvalid 表示识别到图片类型但配置头无效。
	AvatarHeaderInvalid Reason = "avatar_header_invalid"
	// AvatarSideLimit 表示宽或高超出允许范围。
	AvatarSideLimit Reason = "avatar_side_limit"
	// AvatarPixelLimit 表示图片总像素超过限制。
	AvatarPixelLimit Reason = "avatar_pixel_limit"
	// AvatarJPEGTail 表示 JPEG 结束标记不符合要求。
	AvatarJPEGTail Reason = "avatar_jpeg_tail"
	// AvatarPNGTail 表示 PNG 结束块不符合要求。
	AvatarPNGTail Reason = "avatar_png_tail"
	// AvatarWebPFrame 表示 WebP 容器长度或帧校验失败。
	AvatarWebPFrame Reason = "avatar_webp_frame"
	// AvatarDecodeCanceled 表示等待解码时请求已取消或超时。
	AvatarDecodeCanceled Reason = "avatar_decode_canceled"
	// AvatarDecodeFailed 表示完整解码失败。
	AvatarDecodeFailed Reason = "avatar_decode_failed"
	// AvatarDecodeMismatch 表示实际解码结果与图片头不一致。
	AvatarDecodeMismatch Reason = "avatar_decode_mismatch"
	// AvatarDBUnavailable 表示元数据连接未初始化。
	AvatarDBUnavailable Reason = "avatar_db_unavailable"
	// AvatarBucketUnavailable 表示对象存储未初始化。
	AvatarBucketUnavailable Reason = "avatar_bucket_unavailable"
	// AvatarCategoryWrite 表示创建专用分类失败。
	AvatarCategoryWrite Reason = "avatar_category_write"
	// AvatarCategoryInactive 表示没有可用的头像分类。
	AvatarCategoryInactive Reason = "avatar_category_inactive"
	// AvatarPendingWrite 表示登记待核验记录失败。
	AvatarPendingWrite Reason = "avatar_pending_write"
	// AvatarObjectPut 表示上传对象失败。
	AvatarObjectPut Reason = "avatar_object_put"
	// AvatarObjectOpen 表示打开对象失败。
	AvatarObjectOpen Reason = "avatar_object_open"
	// AvatarObjectRead 表示读取对象流失败。
	AvatarObjectRead Reason = "avatar_object_read"
	// AvatarSizeMismatch 表示对象字节数不匹配。
	AvatarSizeMismatch Reason = "avatar_size_mismatch"
	// AvatarDigestMismatch 表示对象内容摘要不匹配。
	AvatarDigestMismatch Reason = "avatar_digest_mismatch"
	// AvatarReadyWrite 表示更新已核验状态失败。
	AvatarReadyWrite Reason = "avatar_ready_write"
	// AvatarMetadataRead 表示查询或解析头像元数据失败。
	AvatarMetadataRead Reason = "avatar_metadata_read"
	// AvatarNotReadyOrMissing 表示未找到符合读取条件的记录。
	AvatarNotReadyOrMissing Reason = "avatar_not_ready_or_missing"
)

// platformReason 仅批准平台明确声明的原因，拒绝任意拼接的字符串。
func platformReason(reason Reason) bool {
	switch reason {
	case AvatarTargetInvalid, AvatarEmpty, AvatarBytesLimit, AvatarFormatUnsupported, AvatarHeaderInvalid,
		AvatarSideLimit, AvatarPixelLimit, AvatarJPEGTail, AvatarPNGTail, AvatarWebPFrame,
		AvatarDecodeCanceled, AvatarDecodeFailed, AvatarDecodeMismatch,
		AvatarDBUnavailable, AvatarBucketUnavailable, AvatarCategoryWrite, AvatarCategoryInactive, AvatarPendingWrite,
		AvatarObjectPut, AvatarObjectOpen, AvatarObjectRead, AvatarSizeMismatch, AvatarDigestMismatch,
		AvatarReadyWrite, AvatarMetadataRead, AvatarNotReadyOrMissing:
		return true
	}
	return false
}
