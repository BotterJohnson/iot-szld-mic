package preview

import (
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// Snapshot 是同一数据库快照中的账号、动作、有效角色和设备判定结果。
type Snapshot struct {
	Enabled, MobileVerified, ActionEnabled, DeviceAllowed bool
	Roles                                                 []*pb.PreviewRole
}

// Decide 逐个角色核验所有字段。设备操作还须通过 V2 函数，绝不从汇总字段反推动作权限。
func (s Snapshot) Decide(req *pb.PreviewPermissionRequest) *pb.PreviewPermissionReply {
	out := &pb.PreviewPermissionReply{Roles: s.Roles}
	switch {
	case !s.Enabled:
		out.ReasonCode = "account_disabled"
	case req.Client == "mini" && !s.MobileVerified:
		out.ReasonCode = "mobile_unverified"
	case !s.ActionEnabled:
		out.ReasonCode = "action_unavailable"
	case len(s.Roles) == 0:
		out.ReasonCode = "no_effective_role"
	}
	if out.ReasonCode != "" {
		return out
	}
	var action, scope bool
	for _, role := range s.Roles {
		action = action || role.ActionMatched
		scope = scope || (role.ActionMatched && role.ScopeMatched)
		role.Matched = role.ActionMatched && role.ScopeMatched && covers(role.Fields, req.WriteFields) &&
			(req.DeviceId == nil || s.DeviceAllowed)
		if !role.Matched {
			continue
		}
		out.Allowed = true
		for _, field := range role.Fields {
			code := grantfields.Canonical(field.Code)
			if grantfields.Allowed(code, false) && (field.AccessLevel == "read" || field.AccessLevel == "write") {
				out.ReadableFields = append(out.ReadableFields, code)
			}
			if field.AccessLevel == "write" && grantfields.Allowed(field.Code, true) {
				out.WritableFields = append(out.WritableFields, field.Code)
			}
		}
	}
	switch {
	case out.Allowed:
		out.ReasonCode = "allowed"
	case !action:
		out.ReasonCode = "action_denied"
	case !scope:
		out.ReasonCode = "scope_denied"
	case len(req.WriteFields) > 0:
		out.ReasonCode = "fields_denied"
	default:
		out.ReasonCode = "device_denied"
	}
	slices.Sort(out.ReadableFields)
	slices.Sort(out.WritableFields)
	out.ReadableFields = slices.Compact(out.ReadableFields)
	out.WritableFields = slices.Compact(out.WritableFields)
	return out
}

// covers 只允许当前目录中具有明确写权限的字段，历史只读别名不参与写入匹配。
func covers(fields []*pb.PreviewField, requested []string) bool {
	for _, code := range requested {
		found := false
		for _, f := range fields {
			if f.Code == code && f.AccessLevel == "write" && grantfields.Allowed(code, true) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
