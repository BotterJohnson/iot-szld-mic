package logic

import (
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var observeDenied = status.Error(codes.PermissionDenied, "缺少系统操作主体")
var observeInvalid = status.Error(codes.InvalidArgument, "审计筛选无效")

// validAuditFilter 缺省时间不限制，已设置时间按毫秒和左闭右开区间处理。
func validAuditFilter(f model.AuditFilter) bool {
	if f.Page < 1 || f.Size < 1 || f.Size > 100 || f.Client != "" && f.Client != "web" && f.Client != "mini" || f.Result != "" && f.Result != "success" && f.Result != "failure" && f.Result != "denied" || f.Request != "" && !requestID.MatchString(f.Request) {
		return false
	}
	for _, v := range []*int64{f.From, f.Until} {
		if v != nil && (*v < 0 || *v > 253402300799999) {
			return false
		}
	}
	return f.From == nil || f.Until == nil || *f.From < *f.Until
}
