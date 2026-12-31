package errtrace

// 身份服务头像诊断只记录失败阶段，不含令牌、对象键、账号或完整地址。
const (
	// IdentityAvatarTokenInvalid 表示收到非规范头像令牌。
	IdentityAvatarTokenInvalid Reason = "identity_avatar_token_invalid"
	// IdentityAvatarOriginInvalid 表示无法使用受控来源生成地址。
	IdentityAvatarOriginInvalid Reason = "identity_avatar_origin_invalid"
	// IdentityAvatarDBUnavailable 表示无法访问头像绑定记录。
	IdentityAvatarDBUnavailable Reason = "identity_avatar_db_unavailable"
	// IdentityAvatarNotBound 表示地址未绑定或已撤销。
	IdentityAvatarNotBound Reason = "identity_avatar_not_bound"
	// IdentityAvatarBindingInvalid 表示已有绑定不符合当前归属或地址规则。
	IdentityAvatarBindingInvalid Reason = "identity_avatar_binding_invalid"
)

// identityReason 只接受身份服务预定义的失败原因。
func identityReason(reason Reason) bool {
	switch reason {
	case IdentityAvatarTokenInvalid, IdentityAvatarOriginInvalid, IdentityAvatarDBUnavailable, IdentityAvatarNotBound, IdentityAvatarBindingInvalid:
		return true
	}
	return false
}
