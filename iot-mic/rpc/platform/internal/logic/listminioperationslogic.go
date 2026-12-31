package logic

import (
	"context"
	"slices"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListMiniOperationsLogic 读取授权范围内的小程序设备操作。
type ListMiniOperationsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListMiniOperationsLogic 绑定本次审计请求的上下文和数据库连接。
func NewListMiniOperationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMiniOperationsLogic {
	return &ListMiniOperationsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListMiniOperations 查询授权设备上的小程序用户操作。
func (l *ListMiniOperationsLogic) ListMiniOperations(in *pb.ListMiniOperationsRequest) (*pb.ListMiniOperationsReply, error) {
	if in == nil || (in.UserId == nil && in.DeviceId == nil) || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return nil, status.Error(codes.InvalidArgument, "无效查询条件或分页")
	}
	if !in.AllDevices && (len(in.AllowedDeviceIds) == 0 || (in.DeviceId != nil && !slices.Contains(in.AllowedDeviceIds, *in.DeviceId))) {
		return nil, status.Error(codes.PermissionDenied, "无权查询设备操作")
	}
	if l.svcCtx.DB == nil {
		return nil, auditUnavailable
	}
	// 用同一查询快照计算总数和分页，空页也保留总数，禁止混入后台管理员操作。
	rows, err := l.svcCtx.DB.QueryContext(l.ctx, `WITH authorized AS NOT MATERIALIZED (
    SELECT id, user_id, device_id, action, changed_fields, result, occurred_at
    FROM platform.sys_operation_log
    WHERE client='mini' AND device_id IS NOT NULL
      AND ($1::bigint IS NULL OR user_id=$1)
      AND ($2::bigint IS NULL OR device_id=$2)
      AND ($3 OR device_id=ANY($4::bigint[]))
), page AS (
    SELECT * FROM authorized ORDER BY occurred_at DESC, id DESC LIMIT $5 OFFSET $6
)
SELECT counts.total, p.id, p.user_id, p.device_id, p.action,
       coalesce(array_to_string(p.changed_fields,','),''), p.result, p.occurred_at
FROM (SELECT count(*) AS total FROM authorized) counts LEFT JOIN page p ON true
ORDER BY p.occurred_at DESC, p.id DESC`, in.UserId, in.DeviceId, in.AllDevices, in.AllowedDeviceIds, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, auditUnavailable
	}
	defer rows.Close()
	reply := &pb.ListMiniOperationsReply{}
	for rows.Next() {
		var id, user, device *int64
		var action, result *string
		var fields string
		var at *time.Time
		if err := rows.Scan(&reply.Total, &id, &user, &device, &action, &fields, &result, &at); err != nil {
			return nil, auditUnavailable
		}
		if id == nil {
			continue
		}
		item := &pb.MiniOperation{Id: *id, UserId: *user, DeviceId: *device, Action: *action, Result: *result, OccurredAt: at.Unix()}
		if fields != "" {
			item.ChangedFields = strings.Split(fields, ",")
		}
		reply.Items = append(reply.Items, item)
	}
	if rows.Err() != nil {
		return nil, auditUnavailable
	}
	return reply, nil
}
