package main

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"github.com/zeromicro/go-zero/rest"
	"google.golang.org/grpc"
)

// adminWrite 的 Id 与正式编辑契约一致，只允许通过路径指定。
type adminWrite struct {
	Id   string `path:"id" json:"-"`
	Name string `json:"name"`
}

// auditStub 仅捕获发送到平台的强类型审计，允许模拟平台故障。
type auditStub struct {
	platform.Platform
	records []*platform.RecordOperationRequest
	err     error
}

// RecordOperation 记录请求并模拟下游审计结果。
func (p *auditStub) RecordOperation(_ context.Context, in *platform.RecordOperationRequest, _ ...grpc.CallOption) (*platform.AuditReply, error) {
	p.records = append(p.records, in)
	return &platform.AuditReply{}, p.err
}

// TestAdminWrites 验证路径与正文隔离、真实变更审计和已提交操作的失败边界。
func TestAdminWrites(t *testing.T) {
	profile := &identity.Profile{UserId: 9, Permissions: []string{"user.update", "user.delete", "permission.preview"}, RoleIds: []int64{2}, GroupIds: []int64{-5}}
	audits := &auditStub{}
	s := &svc.ServiceContext{Identity: &identityStub{session: &identity.SessionReply{Profile: profile}}, Platform: audits}
	// 测试只替换客户端，沿用正式追踪与请求处理链。
	server := newGateway(testConfig(t), func(config.Config) *svc.ServiceContext { return s })
	var calls int
	var failure error
	// 模拟已提交更新与结果未知的调用，正文的原值不得出现在审计中。
	update := func(ctx context.Context, actor int64, req *adminWrite) (string, error) {
		if actor != 9 || req.Name != "SECRET_NAME" {
			return "", status.ErrBadRequest
		}
		middleware.MarkDispatch(ctx, "identity")
		calls++
		if failure == nil {
			middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"name"}, AddedIds: []int64{1}, RemovedIds: []int64{2}, Summary: "账号信息已更新"})
		}
		return req.Id, failure
	}
	// 删除只能读取路径与显式约定的查询参数。
	remove := func(ctx context.Context, actor int64, req *adminRead) (string, error) {
		if req.Client != "web" {
			return "", status.ErrBadRequest
		}
		middleware.MarkDispatch(ctx, "identity")
		return req.Id, nil
	}
	server.AddRoute(rest.Route{Method: "PUT", Path: "/test/write/:id", Handler: admin.JSON(s, "user.update", "user", update)})
	server.AddRoute(rest.Route{Method: "DELETE", Path: "/test/write/:id", Handler: admin.Delete(s, "user.delete", "user", remove, "client")})
	server.AddRoute(rest.Route{Method: "POST", Path: "/test/preview/:id", Handler: admin.JSON(s, "permission.preview", "", update)})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	const path = "/test/write/0"
	const body = `{"name":"SECRET_NAME"}`
	for _, invalid := range []string{`{"id":"3","name":"SECRET_NAME"}`, `{"Id":"0","name":"SECRET_NAME"}`, `{"name":"SECRET_NAME","actorId":"9"}`, `{"name":"SECRET_NAME","name":"SECRET_NAME"}`} {
		if w := adminRequest(app, "PUT", path, invalid); w.Code != 400 {
			t.Errorf("冲突正文状态 %d", w.Code)
		}
	}
	if adminRequest(app, "PUT", path+"?id=1", body).Code != 400 || adminRequest(app, "DELETE", path+"?client=web", body).Code != 400 || len(audits.records) != 0 || calls != 0 {
		t.Fatal("无效参数触发分派或写审计")
	}
	w := adminRequest(app, "PUT", path, body)
	var response status.Response[string]
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Data != "0" || len(audits.records) != 1 || calls != 1 {
		t.Fatalf("合法更新处理异常 %d %s", w.Code, w.Body.String())
	}
	a := audits.records[0]
	if a.RequestId != response.TraceID || a.RequestId == "" || a.GetUserId() != 9 || a.Action != "user.update" || a.Client != "web" || a.ResourceType != "user" || a.ResourceId == nil || *a.ResourceId != 0 || a.Result != "success" || !slices.Equal(a.ChangedFields, []string{"name"}) || !slices.Equal(a.RoleIds, profile.RoleIds) || !slices.Equal(a.GroupIds, profile.GroupIds) || !slices.Equal(a.AddedIds, []int64{1}) || !slices.Equal(a.RemovedIds, []int64{2}) || a.ChangeSummary != "账号信息已更新" || strings.Contains(a.String(), "SECRET_") {
		t.Fatal("成功审计与真实主体、追踪号或变更不符")
	}
	failure = context.DeadlineExceeded
	if adminRequest(app, "PUT", path, body).Code != 504 || len(audits.records) != 2 || audits.records[1].ReasonCode != "outcome_unknown" || audits.records[1].Result != "failure" || calls != 2 {
		t.Fatal("未知结果被重试或错误标为已完成")
	}
	failure = nil
	if adminRequest(app, "POST", "/test/preview/0", body).Code != 200 || len(audits.records) != 2 {
		t.Fatal("只读预览产生写审计")
	}
	audits.err = errors.New("SECRET_AUDIT")
	if adminRequest(app, "DELETE", path+"?client=web", "").Code != 200 || len(audits.records) != 3 || strings.Contains(logs.String(), "SECRET_") || !strings.Contains(logs.String(), "操作审计失败") {
		t.Fatal("审计故障导致已提交删除报错、泄密或缺失警报")
	}
}
