package request

import (
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
)

// ParseID 只接受有符号 64 位整数的十进制写法，允许零与负数。
func ParseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || strconv.FormatInt(id, 10) != raw {
		return 0, status.ErrBadRequest
	}
	return id, nil
}
