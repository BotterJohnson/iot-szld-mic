package main

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
	"strings"
	"testing"
)

// otaBackend 核对真实路由传给下游的主体与参数。
type otaBackend struct {
	device.Device
	preview *device.OtaPreview
	allowed bool
}

// PreviewOta 回显大主键与批次。
func (s *otaBackend) PreviewOta(_ context.Context, in *device.OtaPreview, _ ...grpc.CallOption) (*device.OtaTaskView, error) {
	s.preview = in
	id := int64(9007199254740993)
	return &device.OtaTaskView{Id: id, Version: "0019", Items: []*device.OtaTargetView{{DeviceId: in.DeviceIds[0], BatchId: &id}}}, nil
}

// VerifyFaultImage 只允许核验同一台设备的私有图片。
func (s *otaBackend) VerifyFaultImage(_ context.Context, in *device.VerifyFaultImageRequest, _ ...grpc.CallOption) (*device.VerifyFaultImageReply, error) {
	return &device.VerifyFaultImageReply{Allowed: s.allowed && in.DeviceId == 1 && in.FileId == 2}, nil
}

// otaFiles 同时记录审计和平台读取次数。
type otaFiles struct {
	auditStub
	reads  int
	stored *platform.StoreDeviceFileRequest
}

// ReadFaultImage 模拟已核验的图片内容。
func (f *otaFiles) ReadFaultImage(context.Context, *platform.ReadFaultImageRequest, ...grpc.CallOption) (*platform.FaultImageContent, error) {
	f.reads++
	return &platform.FaultImageContent{Content: []byte("abc"), Mime: "image/png"}, nil
}

// StoreDeviceFile 返回已登记的文件编号。
func (f *otaFiles) StoreDeviceFile(_ context.Context, in *platform.StoreDeviceFileRequest, _ ...grpc.CallOption) (*platform.StoredDeviceFile, error) {
	f.stored = in
	return &platform.StoredDeviceFile{Id: 7, Mime: "image/png", Size: int64(len(in.Content)), Sha256: strings.Repeat("a", 64)}, nil
}

// TestOtaRoutes 通过真实网关检查固定动作、主体来源、严格参数、审计及私有文件边界。
func TestOtaRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 9, Permissions: []string{"ota.read"}, ActionScopes: []*identity.GrantScope{{DeviceIds: []int64{1}}}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	d := &otaBackend{}
	f := &otaFiles{}
	// 替换下游服务，保留网关实际解码和审计。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Device: d, Platform: f}
	}))
	captureLogs(t)
	// 所有读写和附件路径都必须先核对各自的动作，不允许共用更宽泛的权限。
	p.Permissions = nil
	for _, route := range []struct{ method, path, action string }{
		{"GET", "/api/v1/ota/firmware", "firmware.read"},
		{"POST", "/api/v1/ota/firmware", "firmware.write"},
		{"PUT", "/api/v1/ota/firmware/1", "firmware.write"},
		{"GET", "/api/v1/ota/settings/1", "ota.read"},
		{"PUT", "/api/v1/ota/settings/1", "ota.configure"},
		{"POST", "/api/v1/ota/tasks", "firmware.upgrade"},
		{"GET", "/api/v1/ota/tasks", "ota.read"},
		{"GET", "/api/v1/ota/tasks/1", "ota.read"},
		{"POST", "/api/v1/ota/batches/1/release", "firmware.upgrade"},
		{"POST", "/api/v1/ota/batches/1/pause", "firmware.upgrade"},
		{"POST", "/api/v1/ota/targets/1/review", "ota.review"},
		{"POST", "/api/v1/ota/files", "firmware.write"},
		{"POST", "/api/v1/devices/1/fault-images", "device_fault.report"},
		{"GET", "/api/v1/devices/1/fault-images/2", "device_fault.read"},
	} {
		before := len(id.actions)
		if adminRequest(app, route.method, route.path, "").Code != 403 || len(id.actions) != before+1 || id.actions[before].Action != route.action {
			t.Fatalf("路由未按指定动作校验 %s %s", route.method, route.path)
		}
	}
	p.Permissions = []string{"ota.read"}
	const path = "/api/v1/ota/tasks"
	const body = `{"firmwareId":"88","deviceIds":["1"],"batchSize":1}`
	if adminRequest(app, "POST", path, body).Code != 403 {
		t.Fatal("只读权限不得建立任务")
	}
	p.Permissions = []string{"firmware.upgrade", "device_fault.read", "device_fault.report"}
	if adminRequest(app, "POST", path, `{"actorId":"42"}`).Code != 400 {
		t.Fatal("不能伪造主体")
	}
	w := adminRequest(app, "POST", path, body)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"batchId":"9007199254740993"`) || d.preview.GetAccess().GetActorId() != 9 || len(d.preview.Access.Scopes) != 1 || len(f.records) == 0 || f.records[0].GetResourceId() != 9007199254740993 {
		t.Fatalf("主体或任务转换错误 %d", w.Code)
	}
	const images = "/api/v1/devices/1/fault-images"
	if adminRequest(app, "GET", images+"/2", "").Code != 404 || f.reads != 0 {
		t.Fatal("未绑定不可读取")
	}
	d.allowed = true
	if adminRequest(app, "GET", images+"/2", "").Code != 200 || f.reads != 1 {
		t.Fatal("图片查看失败")
	}
	if adminRequest(app, "POST", images, `{"name":"a.png","contentBase64":"YWJj"}`).Code != 200 || f.stored.GetPurpose() != "fault" || f.stored.ActorId != 9 {
		t.Fatal("图片上传失败")
	}
	if adminRequest(app, "POST", "/api/v1/devices/2/fault-images", `{"name":"a.png","contentBase64":"YWJj"}`).Code != 404 {
		t.Fatal("不可越权上传")
	}
}
