// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package deviceadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListFieldOptionsHandler 单独检查字段目录权限，不接受客户端提交的字段或范围。
func ListFieldOptionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// Web 和小程序管理共用同一份字段目录。
	query := func(ctx context.Context, _ int64, _ *struct{}) (types.DeviceAdminFieldsData, error) {
		return deviceadmin.NewListFieldOptionsLogic(ctx, svcCtx).ListFieldOptions()
	}
	return admin.Query(svcCtx, "field_scope.read", nil, query)
}
