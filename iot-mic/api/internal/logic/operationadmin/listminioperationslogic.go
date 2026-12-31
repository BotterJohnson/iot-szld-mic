// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package operationadmin

import (
	"context"
	"slices"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListMiniOperationsLogic 按当前后台操作者的设备范围读取小程序操作。
type ListMiniOperationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询小程序设备操作
func NewListMiniOperationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMiniOperationsLogic {
	return &ListMiniOperationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListMiniOperations 使用本次核验的管理员权限过滤设备和变更字段。
func (l *ListMiniOperationsLogic) ListMiniOperations(actorID int64, req *types.OperationAdminRequest) (types.OperationAdminData, error) {
	var out types.OperationAdminData
	if req.UserId == "" && req.DeviceId == "" || req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	query := &platform.ListMiniOperationsRequest{Page: req.Page, PageSize: req.PageSize}
	if req.UserId != "" {
		id, err := request.ParseID(req.UserId)
		if err != nil {
			return out, err
		}
		query.UserId = &id
	}
	if req.DeviceId != "" {
		id, err := request.ParseID(req.DeviceId)
		if err != nil {
			return out, err
		}
		query.DeviceId = &id
	}
	middleware.MarkDispatch(l.ctx, "identity")
	grants, err := l.svcCtx.Identity.GetGrantScope(l.ctx, &identity.GetGrantScopeRequest{ActorId: actorID})
	if err != nil {
		return out, err
	}
	allowed := make(map[int64]bool)
	for _, scope := range grants.GetScopes() {
		if scope.GetAll() {
			query.AllDevices = true
			break
		}
		for _, id := range scope.GetDeviceIds() {
			if !allowed[id] {
				query.AllowedDeviceIds = append(query.AllowedDeviceIds, id)
				allowed[id] = true
			}
		}
	}
	if !query.AllDevices && (len(allowed) == 0 || query.DeviceId != nil && !allowed[*query.DeviceId]) {
		return out, status.ErrForbidden
	}
	middleware.MarkDispatch(l.ctx, "platform")
	reply, err := l.svcCtx.Platform.ListMiniOperations(l.ctx, query)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.OperationAdminItem, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil || !query.AllDevices && !allowed[item.DeviceId] ||
			query.UserId != nil && item.UserId != *query.UserId || query.DeviceId != nil && item.DeviceId != *query.DeviceId {
			return types.OperationAdminData{}, status.ErrUnavailable
		}
		visible := make([]string, 0, len(item.ChangedFields))
		for _, field := range item.ChangedFields {
			for _, scope := range grants.Scopes {
				if (scope.GetAll() || slices.Contains(scope.GetDeviceIds(), item.DeviceId)) && slices.Contains(scope.GetReadableFields(), field) {
					visible = append(visible, field)
					break
				}
			}
		}
		out.Items = append(out.Items, types.OperationAdminItem{
			Id: strconv.FormatInt(item.Id, 10), UserId: strconv.FormatInt(item.UserId, 10), DeviceId: strconv.FormatInt(item.DeviceId, 10),
			Action: item.Action, Result: item.Result, OccurredAt: item.OccurredAt, ChangedFields: visible,
		})
	}
	return out, nil
}
