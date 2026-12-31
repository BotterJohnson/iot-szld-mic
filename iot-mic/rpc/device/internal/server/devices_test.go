package server

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestDeviceListBounds 越界分页和非法文本在读库前拒绝，错误不回显查询词。
func TestDeviceListBounds(t *testing.T) {
	service := NewDeviceServer(&svc.ServiceContext{})
	for _, req := range []*pb.ListDevicesRequest{
		{Page: 0, PageSize: 1}, {Page: 1, PageSize: 0}, {Page: 1, PageSize: 101},
		{Page: 1, PageSize: 1, Keyword: "SECRET\x00"},
		{Page: 1, PageSize: 1, Keyword: strings.Repeat("号", 129)},
	} {
		if _, err := service.ListDevices(t.Context(), req); status.Code(err) != codes.InvalidArgument || strings.Contains(err.Error(), "SECRET") {
			t.Fatal("非法参数应拒绝且不回显原文")
		}
	}
}

// TestDeviceScopeDenied 范围为空不查库，超出授权范围的详情与查无设备统一返回不存在。
func TestDeviceScopeDenied(t *testing.T) {
	service := NewDeviceServer(&svc.ServiceContext{})
	scopes := []*pb.GrantDeviceScope{{ReadableFields: []string{"sn"}}}
	reply, err := service.ListDevices(t.Context(), &pb.ListDevicesRequest{Page: 1, PageSize: 100, Keyword: strings.Repeat("号", 128), Scopes: scopes})
	if err != nil || reply.GetTotal() != 0 || len(reply.GetItems()) != 0 {
		t.Fatal("空范围应返回空页")
	}
	scopes = append(scopes, &pb.GrantDeviceScope{DeviceIds: []int64{0}, ReadableFields: []string{"firmware_version"}})
	if _, err := service.GetDevice(t.Context(), &pb.GetDeviceRequest{Id: -7, Scopes: scopes}); status.Code(err) != codes.NotFound {
		t.Fatal("范围外详情应返回不存在")
	}
}
