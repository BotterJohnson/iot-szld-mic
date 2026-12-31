package server

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestCatalogValidation 目录写入和检索的非法输入须在查库前拦截，错误不可含原值。
func TestCatalogValidation(t *testing.T) {
	ctx := t.Context()
	s := NewDeviceServer(&svc.ServiceContext{})
	enabled, zero := false, int64(0)
	// 逐个核对独立 RPC 的校验结果，不输出合成输入内容。
	reject := func(_ any, err error) {
		t.Helper()
		if status.Code(err) != codes.InvalidArgument || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("应拒绝不合规输入，实际状态为 %s", status.Code(err))
		}
	}
	reject(s.ListProducts(ctx, &pb.CatalogListRequest{Page: 0, PageSize: 10}))
	reject(s.ListModels(ctx, &pb.CatalogModelListRequest{Page: 1, PageSize: 101}))
	reject(s.ListHardware(ctx, &pb.CatalogListRequest{Keyword: "SECRET\x00", Page: 1, PageSize: 20}))
	reject(s.CreateProduct(ctx, &pb.CatalogCreateRequest{Code: "P", Name: "产品"}))
	reject(s.CreateProduct(ctx, &pb.CatalogCreateRequest{Code: strings.Repeat("甲", 65), Name: "产品", Enabled: &enabled}))
	reject(s.CreateModel(ctx, &pb.CatalogModelCreateRequest{Code: "M", Name: "型号", Enabled: &enabled}))
	for _, code := range []string{"1", "0xAF", "00AG", "00000", "００ＡＦ", "ſ000", "SECRET"} {
		reject(s.CreateHardware(ctx, &pb.CatalogCreateRequest{Code: code, Name: "硬件", Enabled: &enabled}))
	}
	reject(s.UpdateProduct(ctx, &pb.CatalogUpdateRequest{Name: "产品"}))
	reject(s.UpdateModel(ctx, &pb.CatalogModelUpdateRequest{Id: &zero, Name: "型号"}))
	reject(s.UpdateHardware(ctx, &pb.CatalogUpdateRequest{Id: &zero, Name: strings.Repeat("名", 101)}))
	reject(s.UpdateProduct(ctx, &pb.CatalogUpdateRequest{Id: &zero, Name: "  "}))
	reject(s.SetProductStatus(ctx, &pb.CatalogStatusRequest{Id: &zero}))
	reject(s.SetModelStatus(ctx, &pb.CatalogStatusRequest{Enabled: &enabled}))
	reject(s.SetHardwareStatus(ctx, nil))
}
