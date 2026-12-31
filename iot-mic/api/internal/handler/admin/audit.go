package admin

import (
	"context"
	"net/http"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"github.com/zeromicro/go-zero/core/logx"
	"go.opentelemetry.io/otel/trace"
)

// operationKey 将平台操作审计限定在单个已授权写请求内。
type operationKey struct{}

// WithOperation 绑定身份 RPC 核验的主体和来源，目标取本人编号或已验证的路径。
func WithOperation(ctx context.Context, p *identity.Profile, action, resource, pathID string) context.Context {
	op := &platform.RecordOperationRequest{
		Client: "web", UserId: &p.UserId, Action: action, ResourceType: resource,
		RoleIds: p.RoleIds, GroupIds: p.GroupIds, RequestId: trace.SpanContextFromContext(ctx).TraceID().String(),
	}
	ctx = context.WithValue(ctx, operationKey{}, op)
	if pathID != "" {
		Target(ctx, pathID)
	}
	return ctx
}

// Target 在新增成功后使用业务返回的目标编号，不接受请求正文覆盖路径。
func Target(ctx context.Context, raw string) {
	op, _ := ctx.Value(operationKey{}).(*platform.RecordOperationRequest)
	if op != nil && op.ResourceId == nil {
		if id, err := request.ParseID(raw); err == nil {
			op.ResourceId = &id
			if op.ResourceType == "device" {
				op.DeviceId = &id
			}
		}
	}
}

// Resource 为同一授权动作区分 Web 和小程序的资源类别，仅传固定名称。
func Resource(ctx context.Context, resource string) {
	if op, ok := ctx.Value(operationKey{}).(*platform.RecordOperationRequest); ok {
		op.ResourceType = resource
	}
}

// RecordOperation 使用 WithOperation 返回的上下文，仅上报真实变更摘要。
// 审计失败只能告警，不能把已提交操作变为可重试错误。
func RecordOperation(ctx context.Context, client platform.Platform, err error) {
	op := ctx.Value(operationKey{}).(*platform.RecordOperationRequest)
	op.Result = "success"
	if err != nil {
		code, _ := status.Error(ctx, err)
		op.Result = "failure"
		if code == http.StatusForbidden || code == http.StatusUnauthorized {
			op.Result = "denied"
		}
		if code >= 500 {
			// 依赖故障时写入结果可能未知，细分首因仅随追踪号写入运行日志。
			op.ReasonCode = "outcome_unknown"
		} else {
			op.ReasonCode = string(status.FailureReason(ctx, code))
		}
	} else if change := middleware.AdminChange(ctx); change != nil {
		op.ChangedFields, op.AddedIds, op.RemovedIds, op.ChangeSummary = change.ChangedFields, change.AddedIds, change.RemovedIds, change.Summary
	}
	// 为 HTTP 响应保留余量。若调用方已经断开，仍用独立的短时限记录结果。
	budget := 500 * time.Millisecond
	if deadline, ok := ctx.Deadline(); ok && ctx.Err() == nil {
		budget = min(budget, time.Until(deadline)-100*time.Millisecond)
	}
	if client != nil && budget > 0 {
		// 审计保留原追踪号，但其错误不能覆盖业务首因。
		auditCtx, cancel := context.WithTimeout(errtrace.Begin(context.WithoutCancel(ctx)), budget)
		defer cancel()
		if reply, auditErr := client.RecordOperation(auditCtx, op); auditErr == nil && reply != nil {
			return
		}
	}
	logx.WithContext(ctx).Errorw("操作审计失败", logx.Field("action", op.Action), logx.Field("requestId", op.RequestId))
}
