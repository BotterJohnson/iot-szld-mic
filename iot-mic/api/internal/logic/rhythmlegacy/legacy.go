package rhythmlegacy

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// validPage 请求进入下游前校验分页与检索范围。
func validPage(page, size int32, keyword string) bool {
	return page > 0 && size > 0 && size <= 100 && utf8.RuneCountInString(keyword) <= 128 && !strings.ContainsRune(keyword, 0)
}

// validFields 显式区分 false、0 和缺省，并只允许十进制文件引用。
func validFields(name, icon, animation string, enabled *bool, sortOrder, rate *int32) bool {
	if strings.TrimSpace(name) == "" || enabled == nil || sortOrder == nil || rate != nil && *rate < 0 {
		return false
	}
	for _, field := range []string{icon, animation} {
		if field != "" {
			if _, err := request.ParseID(field); err != nil {
				return false
			}
		}
	}
	return true
}

// validProtocol 对旧协议原值仅检查缺省与基本范围，不按档位的分段频率换算。
func validProtocol(protocol, rate, duration *int32) bool {
	return protocol != nil && *protocol >= 0 && rate != nil && duration != nil && *duration > 0
}

// saved 响应主键须与所编辑项一致，日志只记录允许的真实变更字段名。
func saved(ctx context.Context, path string, v *rhythm.LegacySaved, err error) (types.LegacySaved, error) {
	var out types.LegacySaved
	if err != nil {
		return out, err
	}
	if v == nil || path == "" && v.Id <= 0 || path != "" && strconv.FormatInt(v.Id, 10) != path {
		return out, status.ErrUnavailable
	}
	for _, field := range v.ChangedFields {
		switch field {
		case "code", "name", "name_en", "icon", "animation", "color", "enabled", "sort_order", "rate", "protocol_value", "duration_minutes", "group_id":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: v.ChangedFields})
	out.Id = strconv.FormatInt(v.Id, 10)
	return out, nil
}
