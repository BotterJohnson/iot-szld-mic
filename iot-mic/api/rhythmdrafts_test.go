package main

import (
	"context"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"google.golang.org/grpc"
)

// draftGatewayStub 记录网关传递给律动服务的已鉴权请求。
type draftGatewayStub struct {
	rhythm.Rhythm
	level *rhythm.RhythmLevelInput
	query *rhythm.RhythmVersionQuery
}

// SaveRhythmLevel 原样核对版本和模式路径，再返回超出 JS 精度的主键。
func (d *draftGatewayStub) SaveRhythmLevel(_ context.Context, in *rhythm.RhythmLevelInput, _ ...grpc.CallOption) (*rhythm.RhythmDraftResult, error) {
	d.level = in
	return &rhythm.RhythmDraftResult{Id: 9007199254740993, VersionId: in.GetId(), ChangedFields: []string{"level", "segments"}}, nil
}

// ListRhythmVersions 保存网关实际提供的分页默认值。
func (d *draftGatewayStub) ListRhythmVersions(_ context.Context, in *rhythm.RhythmVersionQuery, _ ...grpc.CallOption) (*rhythm.RhythmVersionList, error) {
	d.query = in
	return &rhythm.RhythmVersionList{}, nil
}

// GetRhythmVersion 返回空目录，核对历史主键和可选字段。
func (d *draftGatewayStub) GetRhythmVersion(_ context.Context, in *rhythm.RhythmVersionTarget, _ ...grpc.CallOption) (*rhythm.RhythmVersionDetail, error) {
	return &rhythm.RhythmVersionDetail{Id: in.GetId(), Version: "1.02", Name: "示例目录"}, nil
}

// TestRhythmDraftRoutes 经真实路由验证全部动作的独立权限、严格解码、主体与关联审计。
func TestRhythmDraftRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 19}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	d := &draftGatewayStub{}
	f := &auditStub{}
	// 仅读取合成 RPC，保留会话、参数解析和审计中间件。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Rhythm: d, Platform: f}
	}))
	logs := captureLogs(t)
	// 每条路由在分派前都要单独核对当前动作。
	for _, route := range []struct{ method, path, action string }{
		{"GET", "/api/v1/rhythm/versions", "rhythm.read"},
		{"GET", "/api/v1/rhythm/versions/1", "rhythm.read"},
		{"POST", "/api/v1/rhythm/versions", "rhythm.write"},
		{"PUT", "/api/v1/rhythm/versions/1", "rhythm.write"},
		{"POST", "/api/v1/rhythm/versions/1/categories", "rhythm.write"},
		{"POST", "/api/v1/rhythm/versions/1/categories/1/revise", "rhythm.write"},
		{"PUT", "/api/v1/rhythm/versions/1/categories/1", "rhythm.write"},
		{"DELETE", "/api/v1/rhythm/versions/1/categories/1", "rhythm.write"},
		{"PUT", "/api/v1/rhythm/versions/1/categories/1/modes", "rhythm.write"},
		{"DELETE", "/api/v1/rhythm/versions/1/modes/1", "rhythm.write"},
		{"PUT", "/api/v1/rhythm/versions/1/modes/1/levels", "rhythm.write"},
		{"DELETE", "/api/v1/rhythm/versions/1/levels/1", "rhythm.write"},
		{"POST", "/api/v1/rhythm/level-preview", "rhythm.read"},
		{"PUT", "/api/v1/rhythm/versions/1/modes/1/fit", "rhythm.write"},
		{"POST", "/api/v1/rhythm/versions/1/modes/1/fit-preview", "rhythm.read"},
	} {
		n := len(id.actions)
		if adminRequest(app, route.method, route.path, "").Code != 403 || len(id.actions) != n+1 || id.actions[n].Action != route.action {
			t.Fatalf("权限错误 %s %s", route.method, route.path)
		}
	}
	p.Permissions = []string{"rhythm.read"}
	const url = "/api/v1/rhythm/versions"
	if w := adminRequest(app, "GET", url, ""); w.Code != 200 || d.query.GetPage() != 1 || d.query.GetPageSize() != 20 || !strings.Contains(w.Body.String(), `"items":[]`) {
		t.Fatalf("默认分页或空清单错误 %d", w.Code)
	}
	if w := adminRequest(app, "GET", url+"/-9", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"categories":[]`) {
		t.Fatalf("历史版本主键不兼容 %d", w.Code)
	}
	const path = url + "/-9/modes/0/levels"
	const body = `{"name":"SECRET_LEVEL","code":"A","staticRate":4,"segments":[{"position":1,"rateTenths":40,"durationMinutes":3}]}`
	if adminRequest(app, "PUT", path, body).Code != 403 {
		t.Fatal("不能借读权限写入")
	}
	p.Permissions = []string{"rhythm.write"}
	if adminRequest(app, "PUT", path, `{"actorId":"7"}`).Code != 400 || d.level != nil {
		t.Fatal("客户端不得伪造主体")
	}
	w := adminRequest(app, "PUT", path, body)
	if w.Code != 200 || d.level.GetActorId() != 19 || d.level.GetId() != -9 || d.level.ModeId == nil || *d.level.ModeId != 0 || len(d.level.Segments) != 1 || d.level.Segments[0].RateTenths != 40 || !strings.Contains(w.Body.String(), `"id":"9007199254740993"`) {
		t.Fatalf("路径或正文传递错误 %d", w.Code)
	}
	if len(f.records) != 1 || f.records[0].GetResourceId() != -9 || len(f.records[0].ChangedFields) != 2 {
		t.Fatal("审计未绑定版本或变更字段")
	}
	if strings.Contains(logs.String(), "SECRET_LEVEL") {
		t.Fatal("日志泄露档位原文")
	}
}
