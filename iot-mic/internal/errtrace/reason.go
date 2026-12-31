// Package errtrace 只记录固定原因和经过筛选的数值，不在上下文中保存凭据或请求内容。
package errtrace

import (
	"context"
	"sync/atomic"
)

// Reason 仅接收公共或业务白名单中的固定原因。
type Reason string

// RPC 兜底原因只依赖状态码，不从错误字符串推断业务。
const (
	RPCInvalid         Reason = "rpc_invalid_argument"
	RPCUnauthenticated Reason = "rpc_unauthenticated"
	RPCForbidden       Reason = "rpc_permission_denied"
	RPCNotFound        Reason = "rpc_not_found"
	RPCConflict        Reason = "rpc_conflict"
	RPCLimited         Reason = "rpc_resource_exhausted"
	RPCUnavailable     Reason = "rpc_unavailable"
	RPCTimeout         Reason = "rpc_deadline_exceeded"
	RPCCanceled        Reason = "rpc_canceled"
	RPCInternal        Reason = "rpc_internal"
	RPCPanic           Reason = "rpc_panic"
)

// Detail 只允许图片格式、实际数值和边界值，禁止原始内容、文件名和对象键。
type Detail struct {
	Format        string `json:"format,omitempty"`
	ContentBytes  int64  `json:"contentBytes,omitempty"`
	Width         int64  `json:"width,omitempty"`
	Height        int64  `json:"height,omitempty"`
	Pixels        int64  `json:"pixels,omitempty"`
	MaxBytes      int64  `json:"maxBytes,omitempty"`
	MaxSide       int64  `json:"maxSide,omitempty"`
	MaxPixels     int64  `json:"maxPixels,omitempty"`
	ExpectedBytes int64  `json:"expectedBytes,omitempty"`
}

// failure 将首因、方法和详情一次性发布，避免并发写入时串用。
type failure struct {
	reason Reason
	detail Detail
	method string
}

// scopeKey 限定首因状态只能由本包写入。
type scopeKey struct{}

// Begin 开启独立记录范围，保留追踪号和原请求期限，审计可另开范围。
func Begin(ctx context.Context) context.Context {
	return context.WithValue(ctx, scopeKey{}, new(atomic.Pointer[failure]))
}

// validReason 拒绝未登记的本地和远端原因。
func validReason(reason Reason) bool {
	switch reason {
	case RPCInvalid, RPCUnauthenticated, RPCForbidden, RPCNotFound, RPCConflict, RPCLimited, RPCUnavailable, RPCTimeout, RPCCanceled, RPCInternal, RPCPanic:
		return true
	default:
		return platformReason(reason) || gatewayReason(reason) || identityReason(reason)
	}
}

// RecordFailure 在业务失败点只保留最先报告的白名单原因。
func RecordFailure(ctx context.Context, reason Reason, detail Detail) {
	switch detail.Format {
	case "png", "jpeg", "webp", "image/jpeg", "image/png", "image/webp":
	default:
		detail.Format = ""
	}
	remember(ctx, failure{reason: reason, detail: detail})
}

// remember 不覆盖先前的业务首因，未开启记录时不改变业务行为。
func remember(ctx context.Context, f failure) {
	if state, ok := ctx.Value(scopeKey{}).(*atomic.Pointer[failure]); ok && validReason(f.reason) {
		state.CompareAndSwap(nil, &f)
	}
}

// first 返回快照，防止读取者修改共享状态。
func first(ctx context.Context) failure {
	if state, ok := ctx.Value(scopeKey{}).(*atomic.Pointer[failure]); ok {
		if f := state.Load(); f != nil {
			return *f
		}
	}
	return failure{}
}

// FirstReason 返回当前业务首因，没有记录时为空。
func FirstReason(ctx context.Context) Reason { return first(ctx).reason }

// FirstDetail 返回当前首因的脱敏上下文。
func FirstDetail(ctx context.Context) Detail { return first(ctx).detail }

// FirstMethod 只返回该失败关联的 RPC 方法，本地失败则为空。
func FirstMethod(ctx context.Context) string { return first(ctx).method }
