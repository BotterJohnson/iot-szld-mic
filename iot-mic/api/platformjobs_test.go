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

// platformJobStub 只接收网关核验过的任务定义、控制参数和保留期限。
type platformJobStub struct {
	auditStub
	created   *platform.JobCreate
	triggered *platform.JobTrigger
	applied   *platform.RetentionApply
	purged    *platform.RetentionPurge
}

// ListPlatformJobs 回显旧主键及已登记的处理器。
func (s *platformJobStub) ListPlatformJobs(_ context.Context, in *platform.JobPage, _ ...grpc.CallOption) (*platform.JobList, error) {
	return &platform.JobList{Total: 1, Items: []*platform.JobView{{Id: -8}}, Handlers: []string{"platform.audit_counts"}}, nil
}

// CreatePlatformJob 测试主体来源和大整数主键。
func (s *platformJobStub) CreatePlatformJob(_ context.Context, in *platform.JobCreate, _ ...grpc.CallOption) (*platform.JobSaved, error) {
	s.created = in
	return &platform.JobSaved{Id: 9007199254740993, ChangedFields: []string{"handler_key"}}, nil
}

// UpdatePlatformJob 回显路径主键。
func (s *platformJobStub) UpdatePlatformJob(_ context.Context, in *platform.JobUpdate, _ ...grpc.CallOption) (*platform.JobSaved, error) {
	return &platform.JobSaved{Id: in.GetId()}, nil
}

// SetPlatformJobEnabled 回显显式停用的任务编号。
func (s *platformJobStub) SetPlatformJobEnabled(_ context.Context, in *platform.JobSwitch, _ ...grpc.CallOption) (*platform.JobSaved, error) {
	return &platform.JobSaved{Id: in.GetId()}, nil
}

// TriggerPlatformJob 返回已排队状态，不模拟业务执行成功。
func (s *platformJobStub) TriggerPlatformJob(_ context.Context, in *platform.JobTrigger, _ ...grpc.CallOption) (*platform.JobTriggered, error) {
	s.triggered = in
	return &platform.JobTriggered{Id: 8, RunKey: "manual:xyz", Created: true, Status: "queued"}, nil
}

// ListPlatformJobLogs 回显允许的执行状态。
func (s *platformJobStub) ListPlatformJobLogs(_ context.Context, in *platform.JobLogPage, _ ...grpc.CallOption) (*platform.JobLogList, error) {
	return &platform.JobLogList{Total: 1, Items: []*platform.JobLogView{{Id: 8, JobId: in.GetJobId(), Attempt: 1, Status: "failed"}}}, nil
}

// PreviewPlatformRetention 仅返回范围计数。
func (s *platformJobStub) PreviewPlatformRetention(_ context.Context, in *platform.RetentionQuery, _ ...grpc.CallOption) (*platform.RetentionCounts, error) {
	return &platform.RetentionCounts{Unset: 3, Expired: 1}, nil
}

// ApplyPlatformRetention 记录明确确认的期限设置。
func (s *platformJobStub) ApplyPlatformRetention(_ context.Context, in *platform.RetentionApply, _ ...grpc.CallOption) (*platform.RetentionBatch, error) {
	s.applied = in
	return &platform.RetentionBatch{Affected: 3}, nil
}

// PurgePlatformLogs 记录按类别清理的单批上限。
func (s *platformJobStub) PurgePlatformLogs(_ context.Context, in *platform.RetentionPurge, _ ...grpc.CallOption) (*platform.RetentionBatch, error) {
	s.purged = in
	return &platform.RetentionBatch{Affected: 1}, nil
}

// TestPlatformJobRoutes 通过正式 HTTP 路由验证逐项授权、请求边界、审计与日志脱敏。
func TestPlatformJobRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 7, Permissions: []string{"platform_job.read"}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	client := &platformJobStub{}
	// 只替换网络依赖，保留正式网关中间件。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Platform: client}
	}))
	logs := captureLogs(t)
	// 失败时不输出请求原文与响应内容。
	call := func(method, path, body string, want int) string {
		t.Helper()
		got := adminRequest(app, method, "/api/v1/platform/"+path, body)
		if got.Code != want {
			t.Fatalf("%s %s 得到 %d 预期 %d", method, path, got.Code, want)
		}
		return got.Body.String()
	}
	const create = `{"code":"safe","name":"SECRET_JOB_INPUT","cronExpr":"*/5 * * * *","handlerKey":"platform.audit_counts"}`
	if !strings.Contains(call("GET", "jobs?enabled=false", "", 200), `"id":"-8"`) {
		t.Fatal("历史主键未保留")
	}
	call("GET", "jobs?page=0", "", 400)
	call("POST", "jobs", create, 403)
	call("GET", "job-logs", "", 403)
	p.Permissions = []string{"platform_job.write"}
	call("POST", "jobs", strings.Replace(create, "{", `{"canManageRetention":true,`, 1), 400)
	if !strings.Contains(call("POST", "jobs", create, 200), `"id":"9007199254740993"`) || client.created.GetActorId() != 7 || client.created.GetCanManageRetention() || len(client.records) == 0 || client.records[len(client.records)-1].GetResourceId() != 9007199254740993 {
		t.Fatal("主体、额外权限或目标审计异常")
	}
	call("PUT", "jobs/-8", strings.Replace(create, `"code":"safe",`, "", 1), 200)
	call("PUT", "jobs/0/enabled", "{}", 400)
	call("PUT", "jobs/0/enabled", `{"enabled":false}`, 200)
	call("POST", "jobs/0/trigger", `{"requestId":"manual"}`, 403)
	p.Permissions = []string{"platform_job.run", "platform_job_log.read"}
	call("POST", "jobs/0/trigger", `{"requestId":"bad id"}`, 400)
	if !strings.Contains(call("POST", "jobs/0/trigger", `{"requestId":"manual"}`, 200), `"status":"queued"`) || client.triggered.Id == nil || *client.triggered.Id != 0 {
		t.Fatal("首次尝试被误报")
	}
	call("GET", "job-logs?jobId=0&status=failed", "", 200)
	call("GET", "log-retention/preview?kind=job&days=5", "", 403)
	p.Permissions = []string{"platform_retention.manage"}
	call("GET", "log-retention/preview?kind=job&days=5", "", 200)
	call("POST", "log-retention/apply", `{"kind":"login","days":1,"limit":5,"confirmed":false}`, 400)
	call("POST", "log-retention/purge", `{"kind":"job","limit":1001,"confirmed":true}`, 400)
	if client.applied != nil || client.purged != nil {
		t.Fatal("未确认执行或越界清理")
	}
	call("POST", "log-retention/apply", `{"kind":"operation","days":30,"limit":3,"confirmed":true}`, 200)
	call("POST", "log-retention/purge", `{"kind":"job","limit":1,"confirmed":true}`, 200)
	if client.applied.GetActorId() != 7 || client.purged.GetActorId() != 7 || strings.Contains(logs.String(), "SECRET_JOB_INPUT") {
		t.Fatal("审计主体或日志脱敏错误")
	}
}
