package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// executionClient 捕获每次单机授权和档位选择，不访问设备。
type executionClient struct {
	rhythm.Rhythm
	query             *rhythm.RhythmCatalogQuery
	send              *rhythm.RhythmSendRequest
	protocol          string
	reads, sends      int
	mismatch, timeout bool
}

// GetRhythmCatalog 返回合成目录，保留历史零号、大整数和非法历史媒体值。
func (c *executionClient) GetRhythmCatalog(_ context.Context, in *rhythm.RhythmCatalogQuery, _ ...grpc.CallOption) (*rhythm.RhythmCatalog, error) {
	c.reads++
	c.query = in
	level := &rhythm.RhythmCatalogLevel{Id: 0, Name: "档位", TotalMinutes: 5}
	if c.protocol == "09CA" {
		level.PrescriptionNo = 255
		level.PayloadHex = "FF010228033202"
	} else {
		level.StaticRate = 35
	}
	mode := &rhythm.RhythmCatalogMode{Id: -3, Name: "模式", Icon: "0", Background: "SECRET_OBJECT", Levels: []*rhythm.RhythmCatalogLevel{level}}
	cat := &rhythm.RhythmCatalogCategory{Id: 9007199254740993, Name: "分类", Icon: "-42", Modes: []*rhythm.RhythmCatalogMode{mode}}
	return &rhythm.RhythmCatalog{VersionId: -8, Version: "1.10", Protocol: c.protocol, Categories: []*rhythm.RhythmCatalogCategory{cat}}, nil
}

// SendRhythmLevel 捕获下发次数，请求号不符及超时均不能误报设备确认。
func (c *executionClient) SendRhythmLevel(ctx context.Context, in *rhythm.RhythmSendRequest, _ ...grpc.CallOption) (*rhythm.RhythmCommand, error) {
	c.sends++
	c.send = in
	if c.timeout {
		// 保留实际拦截器，只模拟传输超时。
		invoke := func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
			return grpcstatus.Error(codes.DeadlineExceeded, "SECRET_TRANSFER")
		}
		call := errtrace.UnaryClient(&pb.Rhythm_ServiceDesc)
		return nil, call(ctx, pb.Rhythm_SendRhythmLevel_FullMethodName, in, nil, nil, invoke)
	}
	key := in.RequestId
	if c.mismatch {
		key = "SECRET_OTHER"
	}
	return &rhythm.RhythmCommand{Id: 9007199254740993, RequestId: key, Status: "queued", Protocol: c.protocol}, nil
}

// TestRhythmExecutionRoutes 通过真实管理端路由验证逐次单机授权、参数边界、协议返回和命令审计。
func TestRhythmExecutionRoutes(t *testing.T) {
	const (
		read = "rhythm_device.read"
		send = "rhythm_device.send"
		base = "/api/v1/rhythm/devices/"
		body = `{"dataVersion":"1.10","versionId":"-8","levelId":"0","requestId":"job:1-a.b_2"}`
	)
	p := &identity.Profile{UserId: 9, RoleIds: []int64{7}, Permissions: []string{"rhythm.read", "rhythm.publish", "device_command.send"}}
	ids := &identityStub{session: &identity.SessionReply{Profile: p}}
	audits := &auditStub{}
	client := &executionClient{protocol: "09CA"}
	// 复用网关身份、审计、严格请求解析与错误映射。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: ids, Platform: audits, Rhythm: client}
	}))
	logs := captureLogs(t)
	// 只检查公开字段，失败时不转储原始响应。
	call := func(method, path, payload string, want int) string {
		t.Helper()
		w := adminRequest(app, method, base+path, payload)
		var reply status.Response[json.RawMessage]
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &reply) != nil || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("设备律动请求应为 %d，实为 %d 或响应无效", want, w.Code)
		}
		checkTrace(t, reply.TraceID)
		return string(reply.Data)
	}
	// 目录管理、通用指令权限和空范围都不能代替单机授权。
	call("GET", "-7/catalog", "", 403)
	call("POST", "-7/dispatch", body, 403)
	p.Permissions = []string{read, send}
	call("GET", "-7/catalog", "", 403)
	call("POST", "-7/dispatch", body, 403)
	p.ActionScopes = []*identity.GrantScope{{DeviceIds: []int64{99}}, {DeviceIds: []int64{-7, 0}}}
	call("GET", "8/catalog", "", 403)
	call("POST", "8/dispatch", body, 403)
	p.Permissions = []string{read}
	call("POST", "-7/dispatch", body, 403)
	call("GET", "-7/catalog?granted=true", "", 400)
	call("GET", "-7/catalog?dataVersion=1&dataVersion=2", "", 400)
	call("GET", "-7/catalog?dataVersion=1.10", body, 400)
	if client.reads != 0 || client.sends != 0 {
		t.Fatal("未授权或参数异常仍调用律动服务")
	}
	got := call("GET", "-7/catalog?dataVersion=1.10", "", 200)
	access := client.query.GetAccess()
	if !access.GetGranted() || access.GetActorId() != 9 || access.GetDeviceId() != -7 || client.query.GetDataVersion() != "1.10" || ids.actions[len(ids.actions)-1].Action != read {
		t.Fatal("未按读取动作签出单机授权")
	}
	for _, field := range []string{`"versionId":"-8"`, `"id":"9007199254740993"`, `"icon":"0"`, `"id":"0"`, `"payloadHex":"FF010228033202"`, `"prescriptionNo":255`} {
		if !strings.Contains(got, field) {
			t.Fatal("动态目录缺少必要信息")
		}
	}
	if strings.Contains(got, "staticRate") || client.sends != 0 {
		t.Fatal("动态目录混入静态参数或触发了下发")
	}
	client.protocol = "09C6"
	got = call("GET", "0/catalog?dataVersion=", "", 200)
	if !strings.Contains(got, `"staticRate":35`) || strings.Contains(got, "payloadHex") || strings.Contains(got, "prescriptionNo") || client.query.GetAccess().DeviceId == nil || client.query.GetAccess().GetDeviceId() != 0 {
		t.Fatal("静态协议字段或历史零号错误")
	}
	client.protocol = "wrong"
	call("GET", "0/catalog", "", 503)
	client.protocol = "09CA"
	p.Permissions = []string{send}
	call("GET", "0/catalog", "", 403)
	for _, extra := range []string{`"actorId":42`, `"deviceId":"-8"`, `"granted":true`, `"staticRate":36`, `"payloadHex":"SECRET_FRAME"`, `"protocol":"09C6"`} {
		call("POST", "-7/dispatch", strings.TrimSuffix(body, "}")+","+extra+"}", 400)
	}
	for _, bad := range []string{`{}`, strings.Replace(body, `"0"`, `0`, 1), strings.Replace(body, `"-8"`, `"09"`, 1), strings.Replace(body, "job:1-a.b_2", "bad id", 1), strings.Replace(body, "job:1-a.b_2", strings.Repeat("a", 101), 1)} {
		call("POST", "-7/dispatch", bad, 400)
	}
	if client.sends != 0 {
		t.Fatal("非法请求不应下发")
	}
	got = call("POST", "-7/dispatch", body, 200)
	in := client.send
	if client.sends != 1 || in.GetAccess().GetActorId() != 9 || !in.GetAccess().GetGranted() || in.GetAccess().GetDeviceId() != -7 || in.GetVersionId() != -8 || in.LevelId == nil || in.GetLevelId() != 0 || in.DataVersion != "1.10" || in.RequestId != "job:1-a.b_2" || !strings.Contains(got, `"status":"queued"`) || !strings.Contains(got, `"id":"9007199254740993"`) {
		t.Fatal("下发主体、档位或应答状态错误")
	}
	last := audits.records[len(audits.records)-1]
	if ids.actions[len(ids.actions)-1].Action != send || last.Action != send || last.ResourceType != "device" || last.GetDeviceId() != -7 || last.GetResourceId() != -7 || last.Result != "success" || !slices.Equal(last.ChangedFields, []string{"command"}) {
		t.Fatal("下发审计未关联单机和实际变更字段")
	}
	p.ActionScopes = []*identity.GrantScope{{All: true}}
	client.mismatch = true
	call("POST", "9007199254740993/dispatch", body, 503)
	client.mismatch = false
	client.timeout = true
	call("POST", "9007199254740993/dispatch", strings.Replace(body, "job:1-a.b_2", "SECRET_JOB", 1), 504)
	last = audits.records[len(audits.records)-1]
	if client.sends != 3 || client.send.GetAccess().GetDeviceId() != 9007199254740993 || last.Result != "failure" || len(last.ChangedFields) != 0 || last.ReasonCode != "outcome_unknown" || !strings.Contains(logs.String(), last.RequestId) || !strings.Contains(logs.String(), pb.Rhythm_SendRhythmLevel_FullMethodName) || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("超时重试、结果误报或敏感日志")
	}
}
