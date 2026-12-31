package request

import (
	"strconv"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
)

// TestParseID 保护带符号数据库主键和超大整数精度，拒绝可混淆的写法。
func TestParseID(t *testing.T) {
	for _, raw := range []string{"-9223372036854775808", "-1", "0", "9007199254740993", "9223372036854775807"} {
		id, err := ParseID(raw)
		if err != nil || strconv.FormatInt(id, 10) != raw {
			t.Errorf("合法 ID %q 未原样解析", raw)
		}
	}
	for _, raw := range []string{"", "+1", "-0", "01", " 1", "1.1", "1e3", "9223372036854775808", "-9223372036854775809"} {
		if _, err := ParseID(raw); err != status.ErrBadRequest {
			t.Errorf("非法 ID %q 未拒绝", raw)
		}
	}
}
