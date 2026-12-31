package menuadmin

import (
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
)

// menuParent 空串表示根节点，零和负数均保留为真实父编号。
func menuParent(value *string) (*int64, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	id, err := request.ParseID(*value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// parseTargets 缺省列表不允许替换，只有显式空数组能清空授权。
func parseTargets(raw []string) ([]int64, error) {
	if raw == nil {
		return nil, status.ErrBadRequest
	}
	ids := make([]int64, len(raw))
	for i, value := range raw {
		id, err := request.ParseID(value)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

// targetStrings 将有符号编号保留为十进制字符串，空集合统一输出数组。
func targetStrings(ids []int64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatInt(id, 10)
	}
	return out
}
