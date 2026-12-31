package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// RecordLogoutLogic 记录 Web 会话退出。
type RecordLogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRecordLogoutLogic 绑定当前审计请求的上下文及数据库连接。
func NewRecordLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordLogoutLogic {
	return &RecordLogoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RecordLogout 退出属于会话操作，单独记录且不保存会话标识。
func (l *RecordLogoutLogic) RecordLogout(in *pb.RecordLogoutRequest) (*pb.AuditReply, error) {
	if in == nil || !requestID.MatchString(in.RequestId) {
		return nil, status.Error(codes.InvalidArgument, "无效请求关联号")
	}
	if l.svcCtx.DB == nil {
		return nil, auditUnavailable
	}
	_, err := l.svcCtx.DB.ExecContext(l.ctx, `INSERT INTO platform.sys_operation_log
    (id,client,user_id,action,resource_type,result,request_id)
    VALUES ($1,'web',$2,'auth.logout','session','success',$3)`, idgen.Platform(), in.UserId, in.RequestId)
	if err != nil {
		return nil, auditUnavailable
	}
	return &pb.AuditReply{}, nil
}
