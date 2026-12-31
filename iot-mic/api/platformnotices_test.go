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

// noticeClient 只捕获会话主体和公告目标。
type noticeClient struct {
	auditStub
	inbox *platform.PlatformInboxQuery
	mark  *platform.PlatformInboxTarget
}

// ListPlatformInbox 返回本人可见消息。
func (c *noticeClient) ListPlatformInbox(_ context.Context, in *platform.PlatformInboxQuery, _ ...grpc.CallOption) (*platform.PlatformInboxList, error) {
	c.inbox = in
	return &platform.PlatformInboxList{Total: 1, Unread: 1, Items: []*platform.PlatformInboxItem{{Id: 0, Title: "标题", Content: "SECRET_NOTICE"}}}, nil
}

// MarkPlatformNoticeRead 记录当前操作者。
func (c *noticeClient) MarkPlatformNoticeRead(_ context.Context, in *platform.PlatformInboxTarget, _ ...grpc.CallOption) (*platform.PlatformFirstRead, error) {
	c.mark = in
	return &platform.PlatformFirstRead{Id: in.GetId(), Created: true, ReadAtMs: 1234}, nil
}

// CreatePlatformNotice 模拟新增的大整数主键。
func (c *noticeClient) CreatePlatformNotice(_ context.Context, in *platform.PlatformNoticeCreate, _ ...grpc.CallOption) (*platform.PlatformNoticeSaved, error) {
	return &platform.PlatformNoticeSaved{Id: 9007199254740993, Status: "draft", ChangedFields: []string{"content", "title", "audience"}}, nil
}

// PublishPlatformNotice 返回已发布状态，避免审计正文。
func (c *noticeClient) PublishPlatformNotice(_ context.Context, in *platform.PlatformNoticePublish, _ ...grpc.CallOption) (*platform.PlatformNoticeSaved, error) {
	return &platform.PlatformNoticeSaved{Id: in.GetId(), Status: "published", ChangedFields: []string{"status", "published_at"}}, nil
}

// TestPlatformNoticeRoutes 按真实入口覆盖权限、会话范围、首次阅读和日志脱敏。
func TestPlatformNoticeRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 9, Permissions: []string{"platform_notice.write"}}
	c := &noticeClient{}
	// 注入模拟身份和公告服务。
	app := buildHTTP(t, newGateway(testConfig(t), func(cfg config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: cfg, Platform: c, Identity: &identityStub{session: &identity.SessionReply{Profile: p}}}
	}))
	logs := captureLogs(t)
	// 校验状态，避免在失败输出中附带正文。
	call := func(verb, path, body string, want int) string {
		t.Helper()
		r := adminRequest(app, verb, "/api/v1/platform/"+path, body)
		if r.Code != want {
			t.Fatalf("%s 状态 %d 预期 %d", path, r.Code, want)
		}
		return r.Body.String()
	}
	call("GET", "notices", "", 403)
	call("POST", "notices/0/publish", "{}", 403)
	v := call("POST", "notices", `{"title":"公告","content":"SECRET_NOTICE","audience":"web"}`, 200)
	if !strings.Contains(v, "9007199254740993") || len(c.records) != 1 || c.records[0].GetResourceId() != 9007199254740993 {
		t.Fatal("未登记新增目标")
	}
	p.Permissions = []string{"platform_notice.publish"}
	call("POST", "notices/0/publish", "{}", 200)
	call("POST", "notices/0/publish", `{"actorId":"7"}`, 400)
	call("GET", "inbox", "", 403)
	p.Permissions = []string{"platform_inbox.read"}
	call("GET", "inbox?client=mini", "", 400)
	call("GET", "inbox?unreadOnly=true", "", 200)
	if c.inbox.GetActorId() != 9 || c.inbox.Client != "web" || !c.inbox.UnreadOnly {
		t.Fatal("消息范围错误")
	}
	call("POST", "inbox/-3/read", "{}", 403)
	p.Permissions = []string{"platform_inbox.mark"}
	call("POST", "inbox/-3/read", `{"userId":"7"}`, 400)
	call("POST", "inbox/-3/read", "{}", 200)
	if c.mark.GetId() != -3 || c.mark.ActorId != 9 || c.mark.Client != "web" || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("已读或日志错误")
	}
}
