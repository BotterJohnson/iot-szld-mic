package devicecatalog

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// validList 在发起 RPC 前限制检索条件和分页范围。
func validList(keyword string, page, size int32) bool {
	return page > 0 && size > 0 && size <= 100 && utf8.RuneCountInString(keyword) <= 128 && !strings.ContainsRune(keyword, 0)
}

// listData 映射产品或硬件页，空页保留总数并返回空数组。
func listData(reply *device.CatalogListResponse, size int32, err error) (types.CatalogListData, error) {
	var out types.CatalogListData
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(size) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.CatalogItem, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil {
			return types.CatalogListData{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.CatalogItem{
			Id: strconv.FormatInt(item.Id, 10), Code: item.Code, Name: item.Name, Enabled: item.Enabled,
		})
	}
	return out, nil
}

// writeData 核对返回主键，只审计设备服务确认已变更的目录字段名。
func writeData(ctx context.Context, pathID string, reply *device.CatalogWriteResponse, err error) (types.CatalogWriteData, error) {
	var out types.CatalogWriteData
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	id := strconv.FormatInt(reply.Id, 10)
	// 新增必须返回新分配的雪花 ID，编辑和启停保留历史的零值和负主键。
	if pathID == "" && reply.Id <= 0 || pathID != "" && pathID != id {
		return out, status.ErrUnavailable
	}
	for _, field := range reply.ChangedFields {
		switch field {
		case "code", "name", "product_id", "enabled":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: reply.ChangedFields})
	out.Id = id
	return out, nil
}
