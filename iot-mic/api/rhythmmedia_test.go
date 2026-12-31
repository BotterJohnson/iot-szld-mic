package main

import (
	"context"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
)

// mediaProvider 仅在测试中保留上传主体和原始字节。
type mediaProvider struct {
	auditStub
	upload *platform.RhythmMediaUpload
}

// StoreRhythmMedia 回显大整数文件主键。
func (p *mediaProvider) StoreRhythmMedia(_ context.Context, in *platform.RhythmMediaUpload, _ ...grpc.CallOption) (*platform.StoredDeviceFile, error) {
	p.upload = in
	return &platform.StoredDeviceFile{Id: 9007199254740993, Mime: "image/png", Size: int64(len(in.Content)), Sha256: strings.Repeat("a", 64)}, nil
}

// ReadRhythmMedia 返回合成媒体内容。
func (p *mediaProvider) ReadRhythmMedia(_ context.Context, in *platform.RhythmMediaTarget, _ ...grpc.CallOption) (*platform.RhythmMediaContent, error) {
	return &platform.RhythmMediaContent{Mime: "image/png", Content: []byte("abc")}, nil
}

// TestRhythmMediaRoutes 使用正式路由检查权限、主键、审计和内容边界。
func TestRhythmMediaRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 8, Permissions: []string{"rhythm_legacy.write"}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	files := &mediaProvider{}
	// 受控服务只替换网络依赖。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Platform: files}
	}))
	logs := captureLogs(t)
	const root = "/api/v1/rhythm/media"
	const body = `{"name":"SECRET_IMAGE","contentBase64":"YWJj"}`
	if adminRequest(app, "POST", root, body).Code != 403 {
		t.Fatal("编辑权限不含媒体写入")
	}
	p.Permissions = []string{"rhythm_media.write"}
	if adminRequest(app, "POST", root, `{"name":"x","contentBase64":"!"}`).Code != 400 || files.upload != nil {
		t.Fatal("无效编码应在网关拒绝")
	}
	got := adminRequest(app, "POST", root, body)
	if got.Code != 200 || !strings.Contains(got.Body.String(), `"id":"9007199254740993"`) || files.upload.GetActorId() != 8 || len(files.records) == 0 || files.records[len(files.records)-1].GetResourceId() != 9007199254740993 {
		t.Fatal("上传主体、主键或操作审计不符", got.Code)
	}
	if adminRequest(app, "GET", root+"/0", "").Code != 403 {
		t.Fatal("写权限不能读取")
	}
	p.Permissions = []string{"rhythm_media.read"}
	if got := adminRequest(app, "GET", root+"/0", ""); got.Code != 200 || !strings.Contains(got.Body.String(), "YWJj") {
		t.Fatal("读取失败", got.Code)
	}
	if strings.Contains(logs.String(), "SECRET_IMAGE") {
		t.Fatal("日志泄露媒体文件名")
	}
}
