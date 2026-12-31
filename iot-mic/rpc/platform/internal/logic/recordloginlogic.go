package logic

import (
	"context"
	"net/netip"
	"regexp"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// RecordLoginLogic 写入 Web 登录审计。
type RecordLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRecordLoginLogic 绑定当前审计请求的上下文及数据库连接。
func NewRecordLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordLoginLogic {
	return &RecordLoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RecordLogin 记录 Web 登录结果，无法识别账号时将用户 ID 留空。
func (l *RecordLoginLogic) RecordLogin(in *pb.RecordLoginRequest) (*pb.AuditReply, error) {
	if in == nil || !requestID.MatchString(in.RequestId) {
		return nil, status.Error(codes.InvalidArgument, "无效请求关联号")
	}
	switch in.Result {
	case "success":
		if in.UserId == nil {
			return nil, status.Error(codes.InvalidArgument, "登录成功必须关联用户")
		}
	case "failure", "denied":
	default:
		return nil, status.Error(codes.InvalidArgument, "无效登录结果")
	}
	if l.svcCtx.DB == nil {
		return nil, auditUnavailable
	}
	_, err := l.svcCtx.DB.ExecContext(l.ctx, `INSERT INTO platform.sys_login_log
    (id, client, user_id, result, source_network, request_id)
    VALUES ($1, 'web', $2, $3, NULLIF($4, '')::cidr, $5)`,
		idgen.Platform(), in.UserId, in.Result, maskedNetwork(in.Source), in.RequestId)
	if err != nil {
		return nil, auditUnavailable
	}
	return &pb.AuditReply{}, nil
}

var auditUnavailable = status.Error(codes.Unavailable, "平台审计暂不可用")

// maskedNetwork 兼容网关传来的地址和脱敏网段，不保留主机位或无效来源。
func maskedNetwork(source string) string {
	ip, err := netip.ParseAddr(source)
	bits := 128
	if err != nil {
		prefix, err := netip.ParsePrefix(source)
		if err != nil {
			return ""
		}
		ip, bits = prefix.Addr(), prefix.Bits()
	}
	if ip.Is4In6() {
		if bits < 96 {
			return ""
		}
		ip, bits = ip.Unmap(), bits-96
	}
	if ip.Is4() {
		bits = min(bits, 24)
	} else {
		bits = min(bits, 64)
	}
	return netip.PrefixFrom(ip, bits).Masked().String()
}

// 关联号仅允许常见追踪标识，避免写入含空格、换行或分隔符的凭证正文。
var requestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
