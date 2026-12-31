package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// releasesClient 仅替换律动 RPC 调用，记录请求以核验路径、身份和动作。
type releasesClient struct {
	rhythm.Rhythm
	target   *rhythm.RhythmReleaseTarget
	rollback *rhythm.RhythmRollbackTarget
	query    *rhythm.RhythmSelectionQuery
}

// PublishRhythmRelease 回显目标，验证大整数主键不丢精度。
func (c *releasesClient) PublishRhythmRelease(_ context.Context, in *rhythm.RhythmReleaseTarget, _ ...grpc.CallOption) (*rhythm.RhythmReleaseResult, error) {
	c.target = in
	return &rhythm.RhythmReleaseResult{Id: in.GetId(), Version: "1.10", Status: "published", ChangedFields: []string{"status"}}, nil
}

// SetRhythmDefault 返回旧默认版主键，核对网关保留合法零值。
func (c *releasesClient) SetRhythmDefault(_ context.Context, in *rhythm.RhythmReleaseTarget, _ ...grpc.CallOption) (*rhythm.RhythmReleaseResult, error) {
	var previous int64
	return &rhythm.RhythmReleaseResult{Id: in.GetId(), Version: "1.10", Status: "published", IsDefault: true, PreviousDefaultId: &previous, ChangedFields: []string{"is_default"}}, nil
}

// DisableRhythmRelease 只回显服务实际停用的状态。
func (c *releasesClient) DisableRhythmRelease(_ context.Context, in *rhythm.RhythmReleaseTarget, _ ...grpc.CallOption) (*rhythm.RhythmReleaseResult, error) {
	return &rhythm.RhythmReleaseResult{Id: in.GetId(), Version: "1.10", Status: "disabled", ChangedFields: []string{"status"}}, nil
}

// RollbackRhythmRelease 回退时同时标记指定的停用版本。
func (c *releasesClient) RollbackRhythmRelease(_ context.Context, in *rhythm.RhythmRollbackTarget, _ ...grpc.CallOption) (*rhythm.RhythmReleaseResult, error) {
	c.rollback = in
	return &rhythm.RhythmReleaseResult{Id: in.GetId(), Version: "1.9", Status: "published", IsDefault: true, DisabledId: in.DisableId, PreviousDefaultId: in.DisableId, ChangedFields: []string{"status", "is_default"}}, nil
}

// RefreshRhythmRelease 模拟 Redis 不可用，检查下游错误原文不得泄露。
func (c *releasesClient) RefreshRhythmRelease(ctx context.Context, in *rhythm.RhythmReleaseTarget, _ ...grpc.CallOption) (*rhythm.RhythmReleaseResult, error) {
	// 经过实际客户端拦截器，只模拟传输失败。
	invoke := func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
		return grpcstatus.Error(codes.Unavailable, "SECRET_RELEASE_DETAIL")
	}
	client := errtrace.UnaryClient(&pb.Rhythm_ServiceDesc)
	return nil, client(ctx, pb.Rhythm_RefreshRhythmRelease_FullMethodName, in, nil, nil, invoke)
}

// SelectRhythmRelease 返回实际命中的已发布版本。
func (c *releasesClient) SelectRhythmRelease(_ context.Context, in *rhythm.RhythmSelectionQuery, _ ...grpc.CallOption) (*rhythm.RhythmVersionDetail, error) {
	c.query = in
	return &rhythm.RhythmVersionDetail{Id: 9007199254740993, Version: "1.9", Name: "测试", Status: "published", IsDefault: true}, nil
}

// TestRhythmReleaseRoutes 逐个核验发布、停用、切换、回退、刷新和选版的鉴权，再验证实际请求与审计。
func TestRhythmReleaseRoutes(t *testing.T) {
	const prefix = "/api/v1/rhythm/"
	p := &identity.Profile{UserId: 9}
	identityClient := &identityStub{session: &identity.SessionReply{Profile: p}}
	audits := &auditStub{}
	client := &releasesClient{}
	// 保留正式路由、鉴权、解码与错误适配，只替换服务依赖。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: identityClient, Platform: audits, Rhythm: client}
	}))
	logs := captureLogs(t)
	// 逐次传入管理会话，核验 HTTP 状态与脱敏响应。
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := adminRequest(app, method, prefix+path, body)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("%s 路由状态或脱敏错误，预期%d，得到%d", path, want, w.Code)
		}
		return w.Body.String()
	}
	// 调用方即使知道设备或目录主键，也必须拥有当前动作。
	for _, route := range []struct{ path, action string }{
		{"publish", "rhythm.publish"}, {"disable", "rhythm.publish"}, {"default", "rhythm.publish"}, {"rollback", "rhythm.publish"}, {"refresh", "rhythm.refresh"},
	} {
		call("POST", "releases/0/"+route.path, "{}", 403)
		if identityClient.actions[len(identityClient.actions)-1].Action != route.action {
			t.Fatal("动作错误", route.path)
		}
	}
	call("GET", "selection", "", 403)
	if identityClient.actions[len(identityClient.actions)-1].Action != "rhythm.read" {
		t.Fatal("选版需读取权限")
	}
	p.Permissions = []string{"rhythm.read"}
	call("POST", "releases/1/publish", "{}", 403)
	call("GET", "selection?dataVersion=1&dataVersion=2", "", 400)
	call("GET", "selection?actorId=3", "", 400)
	for _, s := range []string{"", "?dataVersion=", "?dataVersion=1.10"} {
		got := call("GET", "selection"+s, "", 200)
		if client.query.GetActorId() != 9 || client.query.DataVersion != strings.TrimPrefix(s, "?dataVersion=") || !strings.Contains(got, `"id":"9007199254740993"`) {
			t.Fatal("选版参数、主体或主键错误")
		}
	}
	p.Permissions = []string{"rhythm.publish"}
	call("POST", "releases/9007199254740993/publish", `{"actorId":42}`, 400)
	call("POST", "releases/9007199254740993/publish", "{}", 200)
	if client.target.GetActorId() != 9 || client.target.GetId() != 9007199254740993 || len(audits.records) != 1 || audits.records[0].GetResourceId() != 9007199254740993 {
		t.Fatal("发布路径、主体或审计错误")
	}
	if !strings.Contains(call("POST", "releases/1/default", "{}", 200), `"previousDefaultId":"0"`) ||
		!strings.Contains(call("POST", "releases/2/disable", "{}", 200), `"status":"disabled"`) {
		t.Fatal("切换或停用返回值错误")
	}
	call("POST", "releases/-1/rollback", `{"disableId":"-1"}`, 400)
	got := call("POST", "releases/-1/rollback", `{"disableId":"0"}`, 200)
	if client.rollback.GetId() != -1 || client.rollback.DisableId == nil || !strings.Contains(got, `"disabledId":"0"`) {
		t.Fatal("回退可选编号丢失")
	}
	p.Permissions = []string{"rhythm.refresh"}
	logs.Reset()
	body := call("POST", "releases/-1/refresh", "{}", 503)
	var response types.RhythmReleaseResponse
	if json.Unmarshal([]byte(body), &response) != nil {
		t.Fatal("刷新失败响应无效")
	}
	checkTrace(t, response.TraceId)
	last := audits.records[len(audits.records)-1]
	if last.RequestId != response.TraceId || last.Result != "failure" || !strings.Contains(logs.String(), response.TraceId) ||
		!strings.Contains(logs.String(), pb.Rhythm_RefreshRhythmRelease_FullMethodName) || !strings.Contains(logs.String(), "rpc_unavailable") {
		t.Fatal("刷新失败未关联审计、调用链和原因")
	}
	if strings.Contains(logs.String(), "SECRET_RELEASE_DETAIL") {
		t.Fatal("下游错误原文泄露")
	}
}
