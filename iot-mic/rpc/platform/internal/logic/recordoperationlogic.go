package logic

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// RecordOperationLogic 记录入口、操作者、目标及结果。
type RecordOperationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRecordOperationLogic 绑定本次审计请求的上下文和数据库连接。
func NewRecordOperationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordOperationLogic {
	return &RecordOperationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RecordOperation 按实际操作者入口记录一次业务操作。
func (l *RecordOperationLogic) RecordOperation(in *pb.RecordOperationRequest) (*pb.AuditReply, error) {
	if in == nil || in.UserId == nil || (in.Client != "web" && in.Client != "mini") ||
		(in.Result != "success" && in.Result != "failure" && in.Result != "denied") ||
		!requestID.MatchString(in.RequestId) || !operationCode.MatchString(in.Action) ||
		len(in.ResourceType) > 64 || !operationCode.MatchString(in.ResourceType) ||
		(in.ReasonCode != "" && (len(in.ReasonCode) > 100 || !operationCode.MatchString(in.ReasonCode))) {
		return nil, status.Error(codes.InvalidArgument, "操作审计参数无效")
	}
	for _, field := range in.ChangedFields {
		if !operationCode.MatchString(field) {
			return nil, status.Error(codes.InvalidArgument, "变更字段名无效")
		}
	}
	if l.svcCtx.DB == nil {
		return nil, auditUnavailable
	}
	_, err := l.svcCtx.DB.ExecContext(l.ctx, `INSERT INTO platform.sys_operation_log
    (id, client, user_id, action, resource_type, resource_id, device_id, changed_fields, request_id, result, reason_code, summary)
    VALUES ($1,$2,$3,$4,$5,$6,$7,$8::text[],$9,$10,NULLIF($11,''),NULLIF($12,''))`,
		idgen.Platform(), in.Client, *in.UserId, in.Action, in.ResourceType, in.ResourceId, in.DeviceId, in.ChangedFields,
		in.RequestId, in.Result, in.ReasonCode, authorizationSummary(in))
	if err != nil {
		return nil, auditUnavailable
	}
	return &pb.AuditReply{}, nil
}

// 差异只接受服务端生成的固定描述，禁止凭证、长数字号码及原始请求格式。
var safeChange = regexp.MustCompile(`^(?:[\p{Han}0-9 。，、：；（）→+.,:;()\[\]_-]|none|selected|all|hidden|read|write|sn|device_no|name|is_wifi_config|last_heartbeat_at|firmware_version|status)+$`)
var longNumber = regexp.MustCompile(`[0-9]{11,}`)

var operationCode = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.]{0,127}$`)

// authorizationSummary 从授权编号和固定差异生成摘要，每类最多列四个编号，截断时显式标明。
func authorizationSummary(in *pb.RecordOperationRequest) string {
	var parts []string
	// 每类单列总数，较大的清单只展示前四个编号。
	add := func(label string, ids []int64) {
		if len(ids) > 0 {
			parts = append(parts, fmt.Sprintf("%s共%d项%v", label, len(ids), ids[:min(4, len(ids))]))
		}
	}
	add("角色", in.RoleIds)
	add("组", in.GroupIds)
	add("新增", in.AddedIds)
	add("移除", in.RemovedIds)
	if in.ChangeSummary != "" {
		summary := in.ChangeSummary
		if !safeChange.MatchString(summary) || longNumber.MatchString(summary) {
			summary = "不合规变更摘要已省略"
		}
		parts = append(parts, summary)
	}
	text := []rune(strings.Join(parts, "，"))
	if len(text) > 500 {
		return string(text[:495]) + "（已截断）"
	}
	return string(text)
}
