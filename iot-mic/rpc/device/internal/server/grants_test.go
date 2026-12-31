package server

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestGrantDeviceSearchLimits 空范围不可访问任何设备，非法分页和查询词不能送到数据库。
func TestGrantDeviceSearchLimits(t *testing.T) {
	service := NewDeviceServer(&svc.ServiceContext{})
	request := &pb.SearchGrantDevicesRequest{Page: 1, PageSize: 20, Scopes: []*pb.GrantDeviceScope{{ReadableFields: []string{"sn"}}}}
	if reply, err := service.SearchGrantDevices(t.Context(), request); err != nil || reply.GetTotal() != 0 || len(reply.GetItems()) != 0 {
		t.Fatal("空清单应返回空页")
	}
	for _, invalid := range []*pb.SearchGrantDevicesRequest{
		{Page: 0, PageSize: 10},
		{Page: 1, PageSize: 0},
		{Page: 1, PageSize: 101},
		{Page: 1, PageSize: 1, Keyword: "SN\x00"},
	} {
		if _, err := service.SearchGrantDevices(t.Context(), invalid); status.Code(err) != codes.InvalidArgument {
			t.Fatal("非法分页或查询词应被拒绝")
		}
	}
}

// TestValidateGrantTargets 在设备服务入口校验读写字段，未知和只读字段不可写。
func TestValidateGrantTargets(t *testing.T) {
	service := NewDeviceServer(&svc.ServiceContext{})
	request := &pb.ValidateGrantTargetsRequest{}
	reply, err := service.ValidateGrantTargets(t.Context(), request)
	if err != nil || !reply.GetValid() || len(reply.GetFields()) != 15 {
		t.Fatal("空请求应返回授权目录")
	}
	request.FieldCodes = []string{"firmware_version", "sn", "name"}
	request.WriteFields = []string{"name", "is_wifi_config"}
	if reply, err := service.ValidateGrantTargets(t.Context(), request); err != nil || !reply.GetValid() {
		t.Fatal("可读字段和允许写入的字段应能一起校验")
	}
	request.WriteFields = []string{"name", "status"}
	if reply, err := service.ValidateGrantTargets(t.Context(), request); err != nil || reply.GetValid() {
		t.Fatal("夹带只读字段应使整批写入授权无效")
	}
	request.FieldCodes = []string{"sn", "unknown_field"}
	request.WriteFields = nil
	if reply, err := service.ValidateGrantTargets(t.Context(), request); err != nil || reply.GetValid() {
		t.Fatal("未知字段应使整批读取授权无效")
	}
}
