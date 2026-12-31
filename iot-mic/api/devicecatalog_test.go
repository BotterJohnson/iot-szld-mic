package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// catalogDevice 记录目录操作次数和请求参数，仅返回合成数据。
type catalogDevice struct {
	device.Device
	calls       int
	method      string
	list        *device.CatalogListRequest
	models      *device.CatalogModelListRequest
	created     *device.CatalogCreateRequest
	createModel *device.CatalogModelCreateRequest
	updateModel *device.CatalogModelUpdateRequest
	status      *device.CatalogStatusRequest
	err         error
}

// ListProducts 模拟无数据分页，验证空页仍保留总数。
func (d *catalogDevice) ListProducts(_ context.Context, req *device.CatalogListRequest, _ ...grpc.CallOption) (*device.CatalogListResponse, error) {
	d.calls++
	d.list = req
	return &device.CatalogListResponse{Total: 1}, d.err
}

// ListModels 模拟启用型号仍归属已停用产品。
func (d *catalogDevice) ListModels(_ context.Context, req *device.CatalogModelListRequest, _ ...grpc.CallOption) (*device.CatalogModelListResponse, error) {
	d.calls++
	d.models = req
	return &device.CatalogModelListResponse{Total: 1, Items: []*device.CatalogModelItem{{Id: -8, ProductId: 0, Enabled: true, ProductEnabled: false}}}, d.err
}

// ListHardware 以带前导零的硬件码验证文本和大整数主键的保真。
func (d *catalogDevice) ListHardware(_ context.Context, req *device.CatalogListRequest, _ ...grpc.CallOption) (*device.CatalogListResponse, error) {
	d.calls++
	d.list = req
	return &device.CatalogListResponse{Total: 1, Items: []*device.CatalogItem{{Id: 9007199254740993, Code: "00AF"}}}, d.err
}

// write 只返回本次发生变更的字段名，模拟下游写入结果。
func (d *catalogDevice) write(method string, id int64, fields ...string) (*device.CatalogWriteResponse, error) {
	d.calls++
	d.method = method
	return &device.CatalogWriteResponse{Id: id, ChangedFields: fields}, d.err
}

// CreateProduct 记录新增产品所用的独立 RPC。
func (d *catalogDevice) CreateProduct(_ context.Context, req *device.CatalogCreateRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.created = req
	return d.write("CreateProduct", 9007199254740993, "code", "name", "enabled")
}

// UpdateProduct 记录编辑产品所用的独立 RPC。
func (d *catalogDevice) UpdateProduct(_ context.Context, req *device.CatalogUpdateRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	if req.Name == "原名称" {
		return d.write("UpdateProduct", req.GetId())
	}
	return d.write("UpdateProduct", req.GetId(), "name")
}

// SetProductStatus 记录启停产品所用的独立 RPC。
func (d *catalogDevice) SetProductStatus(_ context.Context, req *device.CatalogStatusRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.status = req
	return d.write("SetProductStatus", req.GetId(), "enabled")
}

// CreateModel 记录新增型号所用的独立 RPC。
func (d *catalogDevice) CreateModel(_ context.Context, req *device.CatalogModelCreateRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.createModel = req
	return d.write("CreateModel", 9007199254740993, "code", "name", "enabled", "product_id")
}

// UpdateModel 记录编辑型号所用的独立 RPC。
func (d *catalogDevice) UpdateModel(_ context.Context, req *device.CatalogModelUpdateRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.updateModel = req
	return d.write("UpdateModel", req.GetId(), "product_id")
}

// SetModelStatus 记录启停型号所用的独立 RPC。
func (d *catalogDevice) SetModelStatus(_ context.Context, req *device.CatalogStatusRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.status = req
	return d.write("SetModelStatus", req.GetId(), "enabled")
}

// CreateHardware 记录新增硬件码所用的独立 RPC。
func (d *catalogDevice) CreateHardware(_ context.Context, req *device.CatalogCreateRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.created = req
	return d.write("CreateHardware", 9007199254740993, "code", "name", "enabled")
}

// UpdateHardware 记录编辑硬件码所用的独立 RPC。
func (d *catalogDevice) UpdateHardware(_ context.Context, req *device.CatalogUpdateRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	return d.write("UpdateHardware", req.GetId(), "name")
}

// SetHardwareStatus 记录启停硬件码所用的独立 RPC。
func (d *catalogDevice) SetHardwareStatus(_ context.Context, req *device.CatalogStatusRequest, _ ...grpc.CallOption) (*device.CatalogWriteResponse, error) {
	d.status = req
	return d.write("SetHardwareStatus", req.GetId(), "enabled")
}

// TestDeviceCatalogRoutes 通过正式路由验证只读和写入权限分别生效、主键保真和实际变更审计。
func TestDeviceCatalogRoutes(t *testing.T) {
	const (
		root     = "/api/v1/device-catalog/"
		products = root + "products"
		models   = root + "models"
		hardware = root + "hardware"
		read     = "device_catalog.read"
		write    = "device_catalog.write"
	)
	p := &identity.Profile{UserId: 9, Permissions: []string{read}, RoleIds: []int64{2}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	audits := &auditStub{}
	d := &catalogDevice{}
	// 只替换 RPC 客户端，保留实际会话中间件、参数绑定与审计流程。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Device: d, Platform: audits}
	}))
	logs := captureLogs(t)
	// 使用带伪造主体头的请求，核对响应、追踪号和错误脱敏。
	call := func(method, path, body string, want int) status.Response[json.RawMessage] {
		t.Helper()
		w := adminRequest(app, method, path, body)
		var out status.Response[json.RawMessage]
		if w.Code != want || json.Unmarshal(w.Body.Bytes(), &out) != nil ||
			out.TraceID == "" || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("%s %s 预期 %d，实际 %d，或追踪、响应头、脱敏错误", method, path, want, w.Code)
		}
		if want == 200 && out.Code != 0 || want != 200 && (out.Code != want || string(out.Data) != "null") {
			t.Fatal("目录业务响应与 HTTP 状态不一致")
		}
		return out
	}
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest("GET", products, nil))
	if w.Code != 401 || len(id.actions) != 0 {
		t.Fatal("目录列表缺少会话时必须在分派前拒绝")
	}
	const newProduct = `{"code":"P1","name":"SECRET_PRODUCT","enabled":false}`
	call("POST", products, newProduct, 403)
	for _, path := range []string{
		products + "?productId=7", models + "?productId=01", models + "?productId=",
		products + "?enabled=", hardware + "?enabled=bad", hardware + "?page=0",
		products + "?pageSize=101", models + "?keyword=x&keyword=y",
	} {
		call("GET", path, "", 400)
	}
	if d.calls != 0 {
		t.Fatal("只读授权写入或参数不合法时调用了设备服务")
	}
	empty := call("GET", products+"?page=2&pageSize=1", "", 200)
	if d.list == nil || d.list.Enabled != nil || d.list.Page != 2 || d.list.PageSize != 1 ||
		!strings.Contains(string(empty.Data), `"total":1`) || !strings.Contains(string(empty.Data), `"items":[]`) {
		t.Fatal("未按请求分页或空页丢失总数")
	}
	page := call("GET", models+"?productId=0&enabled=true", "", 200)
	if d.models == nil || d.models.ProductId == nil || *d.models.ProductId != 0 || !d.models.GetEnabled() ||
		!strings.Contains(string(page.Data), `"productId":"0"`) || !strings.Contains(string(page.Data), `"enabled":true`) ||
		!strings.Contains(string(page.Data), `"productEnabled":false`) {
		t.Fatal("型号与产品开关或历史主键未区分")
	}
	row := call("GET", hardware+"?keyword=00AF&enabled=false", "", 200)
	if d.list.Enabled == nil || *d.list.Enabled || d.list.Keyword != "00AF" || d.list.Page != 1 || d.list.PageSize != 20 ||
		!strings.Contains(string(row.Data), `"id":"9007199254740993"`) || !strings.Contains(string(row.Data), `"code":"00AF"`) || len(audits.records) != 0 {
		t.Fatal("硬件查询参数、主键或编码错误，或只读查询产生写审计")
	}
	p.Permissions = []string{write}
	call("GET", products, "", 403)
	before := d.calls
	for _, body := range []string{
		`{"code":"ABCD","name":"名称"}`,
		`{"code":"ABCD","name":"名称","enabled":null}`,
		`{"code":"ABCD","name":"名称","enabled":false,"actorId":"9"}`,
	} {
		call("POST", hardware, body, 400)
	}
	call("PUT", products+"/0", `{"name":"名称","code":"x"}`, 400)
	call("PUT", hardware+"/-1/status", `{}`, 400)
	call("PUT", models+"/0", `{"name":"型号","productId":"01"}`, 400)
	call("PUT", models+"/-1/status", `{"enabled":false,"id":"0"}`, 400)
	call("POST", models, `{"code":"M1","name":"型号","enabled":true}`, 400)
	if d.calls != before {
		t.Fatal("缺失字段或非法路径与正文不应分派到设备服务")
	}

	// 一次合法写请求应只分派一次，审计的字段来自真实返回，不能通过输入猜测。
	checkWrite := func(method, path, body, rpc, resource, expected string, fields ...string) {
		t.Helper()
		count, n := d.calls, len(audits.records)
		result := call(method, path, body, 200)
		if d.calls != count+1 || d.method != rpc || len(audits.records) != n+1 || string(result.Data) != `{"id":"`+expected+`"}` {
			t.Fatalf("%s 分派、目标主键或审计错误", rpc)
		}
		audit := audits.records[n]
		if audit.Action != write || audit.Client != "web" || audit.ResourceType != resource ||
			audit.ResourceId == nil || strconv.FormatInt(*audit.ResourceId, 10) != expected ||
			audit.GetUserId() != 9 || audit.RequestId != result.TraceID || audit.Result != "success" ||
			!slices.Equal(audit.ChangedFields, fields) || strings.Contains(audit.String(), "SECRET_") {
			t.Fatalf("%s 审计未使用可信身份、目标、字段或追踪号", rpc)
		}
	}
	checkWrite("POST", products, newProduct, "CreateProduct", "device_product", "9007199254740993", "code", "name", "enabled")
	if d.created.Enabled == nil || *d.created.Enabled || d.created.Code != "P1" || d.created.Name != "SECRET_PRODUCT" {
		t.Fatal("创建产品时显式停用、编码或名称丢失")
	}
	checkWrite("PUT", products+"/0", `{"name":"新名称"}`, "UpdateProduct", "device_product", "0", "name")
	checkWrite("PUT", products+"/0", `{"name":"原名称"}`, "UpdateProduct", "device_product", "0")
	checkWrite("PUT", products+"/-8/status", `{"enabled":false}`, "SetProductStatus", "device_product", "-8", "enabled")
	checkWrite("POST", models, `{"code":"M1","name":"型号","productId":"0","enabled":true}`, "CreateModel", "device_model", "9007199254740993", "code", "name", "enabled", "product_id")
	checkWrite("PUT", models+"/5", `{"name":"型号","productId":"-8"}`, "UpdateModel", "device_model", "5", "product_id")
	if d.createModel.ProductId == nil || *d.createModel.ProductId != 0 || !d.createModel.GetEnabled() || d.updateModel.GetProductId() != -8 {
		t.Fatal("型号新增与换绑未使用正确的产品主键")
	}
	checkWrite("PUT", models+"/5/status", `{"enabled":true}`, "SetModelStatus", "device_model", "5", "enabled")
	checkWrite("POST", hardware, `{"code":"00AF","name":"硬件","enabled":true}`, "CreateHardware", "device_hardware", "9007199254740993", "code", "name", "enabled")
	checkWrite("PUT", hardware+"/8", `{"name":"其他"}`, "UpdateHardware", "device_hardware", "8", "name")
	checkWrite("PUT", hardware+"/8/status", `{"enabled":false}`, "SetHardwareStatus", "device_hardware", "8", "enabled")

	if d.created.Code != "00AF" || d.status.Enabled == nil || *d.status.Enabled {
		t.Fatal("硬件码前导零或停用参数丢失")
	}

	d.err = grpcstatus.Error(codes.AlreadyExists, "SECRET_CONFLICT")
	call("POST", products, newProduct, 409)
	d.err = grpcstatus.Error(codes.FailedPrecondition, "SECRET_DISABLED")
	call("POST", models, `{"code":"M1","name":"型号","productId":"0","enabled":true}`, 409)
	d.err = grpcstatus.Error(codes.NotFound, "SECRET_MISSING")
	call("PUT", hardware+"/8", `{"name":"其他"}`, 404)
	d.err = grpcstatus.Error(codes.DeadlineExceeded, "SECRET_TIMEOUT")
	before = d.calls
	call("POST", products, newProduct, 504)
	audit := audits.records[len(audits.records)-1]
	if d.calls != before+1 || audit.Result != "failure" || audit.ReasonCode != "outcome_unknown" || audit.ResourceId != nil || len(audit.ChangedFields) != 0 {
		t.Fatal("超时写入被重试或错误记录为成功")
	}
	before = d.calls
	p.Permissions = []string{"device.read", "device.update"}
	call("POST", products, newProduct, 403)
	call("GET", models, "", 403)
	id.failure = status.ErrUnavailable
	call("POST", products, newProduct, 503)
	if d.calls != before || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("撤权或鉴权异常仍分派，或日志包含敏感值")
	}
}
