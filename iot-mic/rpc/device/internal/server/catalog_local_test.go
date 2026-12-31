//go:build integration

package server

import (
	"context"
	"crypto/rand"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// TestLocalCatalogRPC 用内存连接经过真实 gRPC 编解码和设备服务，所有写入均在回滚事务中。
func TestLocalCatalogRPC(t *testing.T) {
	tx := deviceTestTx(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	listener := bufconn.Listen(1 << 20)
	defer listener.Close()
	server := grpc.NewServer()
	defer server.Stop()
	pb.RegisterDeviceServer(server, NewDeviceServer(&svc.ServiceContext{Catalog: model.Catalog{DB: tx}}))
	go server.Serve(listener)
	// 此连接只允许进程内通信，不启动额外的本机服务或占用 TCP 端口。
	dial := func(ctx context.Context, _ string) (net.Conn, error) {
		return listener.DialContext(ctx)
	}
	conn, err := grpc.NewClient("passthrough:///device", grpc.WithContextDialer(dial), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal("初始化测试客户端失败")
	}
	defer conn.Close()
	client := pb.NewDeviceClient(conn)
	on, off := true, false
	key := rand.Text()
	product, err := client.CreateProduct(ctx, &pb.CatalogCreateRequest{Code: "P" + key, Name: "系列" + key, Enabled: &on})
	if err != nil || product.GetId() <= 0 || !slices.Equal(product.ChangedFields, []string{"code", "name", "enabled"}) {
		t.Fatal("产品创建或审计字段错误", status.Code(err))
	}
	id := product.Id
	newModel := &pb.CatalogModelCreateRequest{Code: "M" + key, Name: "样机", Enabled: &on, ProductId: &id}
	entry, err := client.CreateModel(ctx, newModel)
	if err != nil || entry.GetId() <= 0 || !slices.Contains(entry.ChangedFields, "product_id") {
		t.Fatal("未能绑定启用产品")
	}
	if _, err = client.SetProductStatus(ctx, &pb.CatalogStatusRequest{Id: &id, Enabled: &off}); err != nil {
		t.Fatal("显式 false 应停用产品")
	}
	newModel.Code += "2"
	if _, err = client.CreateModel(ctx, newModel); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("停用产品仍可新增型号")
	}
	models, err := client.ListModels(ctx, &pb.CatalogModelListRequest{ProductId: &id, Page: 1, PageSize: 1})
	if err != nil || models.GetTotal() != 1 || len(models.Items) != 1 || models.Items[0].Id != entry.Id ||
		models.Items[0].ProductEnabled || !models.Items[0].Enabled {
		t.Fatal("应保留原型号且独立返回产品状态")
	}
	page, err := client.ListProducts(ctx, &pb.CatalogListRequest{Keyword: key, Enabled: &off, Page: 1, PageSize: 1})
	if err != nil || page.GetTotal() != 1 || len(page.Items) != 1 || page.Items[0].Id != id || page.Items[0].Enabled {
		t.Fatal("停用产品应能查询")
	}
	// 选取空闲且带十六进制字母的四位码，不修改开发库已有硬件记录。
	var code string
	if err := tx.QueryRowContext(ctx, `SELECT code FROM (
		SELECT upper(lpad(to_hex(n),4,'0')) AS code FROM generate_series(10,4095) n
	) codes WHERE code ~ '[A-F]' AND NOT EXISTS (SELECT FROM device.device_hardware h WHERE h.code=codes.code) LIMIT 1`).Scan(&code); err != nil {
		t.Fatal("找不到空闲的合成硬件码")
	}
	hardware := &pb.CatalogCreateRequest{Code: strings.ToLower(code), Name: "硬件" + key, Enabled: &off}
	created, err := client.CreateHardware(ctx, hardware)
	if err != nil || created.GetId() <= 0 {
		t.Fatal("硬件创建失败")
	}
	list, err := client.ListHardware(ctx, &pb.CatalogListRequest{Keyword: key, Page: 1, PageSize: 10})
	if err != nil || list.GetTotal() != 1 || len(list.Items) != 1 || list.Items[0].Code != code || list.Items[0].Enabled {
		t.Fatal("硬件码必须保留前导零并转为大写")
	}
	// 唯一冲突会中止当前事务，因此最后核验状态码及错误脱敏。
	hardware.Code = code
	if _, err = client.CreateHardware(ctx, hardware); status.Code(err) != codes.AlreadyExists || strings.Contains(err.Error(), code) {
		t.Fatal("大小写重复码应拒绝且不透出原值")
	}
}
