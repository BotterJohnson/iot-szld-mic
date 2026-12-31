package location

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocationScope 设备定位的每一个动作均须在查库和访问渠道前重新核对范围。
func TestLocationScope(t *testing.T) {
	s := &Service{}
	a := &pb.DeviceAccess{ActorId: 1, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{-2}}}}
	ctx := t.Context()
	// 读取路由、手动发起、设备设置、日历与任务均不得依赖客户端提供的范围。
	reject := func(_ any, err error) {
		t.Helper()
		if status.Code(err) != codes.NotFound {
			t.Errorf("范围外设备应与缺失设备一致，实际 %v", status.Code(err))
		}
	}
	reject(s.GetLocationSetting(ctx, &pb.LocationDevice{Access: a, Id: -1}))
	reject(s.SetLocationSetting(ctx, &pb.LocationSet{Access: a, Id: -1}))
	reject(s.RequestLocation(ctx, &pb.LocationManual{Access: a, Id: -1}))
	reject(s.GetLocationCalendar(ctx, &pb.LocationDevice{Access: a, Id: -1}))
	reject(s.ListLocationTasks(ctx, &pb.LocationTaskQuery{Access: a, Id: -1}))
}

// TestLocationPolicyValidation 保留显式零预算，拒绝无开关、不合理间隔及无效命名。
func TestLocationPolicyValidation(t *testing.T) {
	zero, no := int32(0), false
	if !validPolicy("策略", "cell", &no, 1, 5, &zero) {
		t.Fatal("零预算与停用合法")
	}
	if validPolicy("策略", "cell", &no, 3, 1, &zero) || validPolicy("策略", "cell", nil, 1, 3, &zero) || validPolicy("策略", "cell", &no, 1, 3, nil) || validPolicy(" \n", "cell", &no, 1, 3, &zero) || validPolicy("策略", "https://SECRET", &no, 1, 3, &zero) {
		t.Fatal("未拦截异常策略配置")
	}
}
