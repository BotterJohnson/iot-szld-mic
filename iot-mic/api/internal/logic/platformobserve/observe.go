package platformobserve

import (
	"regexp"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
)

var tracePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var actionPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.]{0,127}$`)

// auditID 将可选历史主键与缺省状态分开。
func auditID(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	n, err := request.ParseID(raw)
	return &n, err
}

// auditString 未识别账号和无设备目标的记录不返回伪造的零主键。
func auditString(v *int64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatInt(*v, 10)
}

// validQuery 拒绝非法入口、结果、时间和关联号，避免将无效条件解释为全量查询。
func validQuery(page, size int32, client, result, trace string, from, until *int64) bool {
	if page < 1 || size < 1 || size > 100 || client != "" && client != "web" && client != "mini" || result != "" && result != "success" && result != "failure" && result != "denied" || trace != "" && !tracePattern.MatchString(trace) {
		return false
	}
	for _, v := range []*int64{from, until} {
		if v != nil && (*v < 0 || *v > 253402300799999) {
			return false
		}
	}
	return from == nil || until == nil || *from < *until
}
