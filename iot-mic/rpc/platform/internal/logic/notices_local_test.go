//go:build integration

package logic

import (
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
	"time"
)

// TestLocalPlatformNotices 在回滚事务中验证定时发布、撤回、两端隔离和首次阅读去重。
func TestLocalPlatformNotices(t *testing.T) {
	// 打开仅供本地隔离回滚用例的事务。
	t.Chdir("../../../..")
	ctx := t.Context()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 外层测试统一回滚。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error(err)
		}
	}()
	var name string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&name) != nil || name != "iot_szld_v2" {
		t.Fatal("开发库不匹配")
	}
	s := &svc.ServiceContext{DB: tx}
	now := time.Now().UnixMilli()
	later, expired := now+3600000, now-3600000
	create := NewCreatePlatformNoticeLogic(ctx, s)
	publish := NewPublishPlatformNoticeLogic(ctx, s)
	inbox := NewListPlatformInboxLogic(ctx, s)
	read := NewMarkPlatformNoticeReadLogic(ctx, s)
	// 同一管理员分别创建不同入口的公告。
	makeDraft := func(audience string) int64 {
		t.Helper()
		v, err := create.CreatePlatformNotice(&pb.PlatformNoticeCreate{ActorId: 1, Audience: audience, Title: "公告", Content: "纯文本"})
		if err != nil || v.GetStatus() != "draft" || v.Id <= 0 {
			t.Fatal("草稿", err)
		}
		return v.Id
	}
	id, mini, future := makeDraft("all"), makeDraft("mini"), makeDraft("web")
	q := &pb.PlatformInboxQuery{ActorId: 2, Client: "web", Page: 1, PageSize: 20}
	// 只检查本次测试生成的主键。
	visible := func(target int64, want bool) {
		t.Helper()
		items, err := inbox.ListPlatformInbox(q)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range items.Items {
			if v.Id == target {
				if !want {
					t.Fatal("不应可见")
				}
				return
			}
		}
		if want {
			t.Fatal("未找到有效公告")
		}
	}
	visible(id, false)
	if _, err = NewUpdatePlatformNoticeLogic(ctx, s).UpdatePlatformNotice(&pb.PlatformNoticeEdit{ActorId: 1, Id: &id, Audience: "all", Title: "发布公告", Content: "更新"}); err != nil {
		t.Fatal(err)
	}
	if _, err = publish.PublishPlatformNotice(&pb.PlatformNoticePublish{ActorId: 1, Id: &id, ExpiresAtMs: &expired}); err == nil {
		t.Fatal("过期时间未拦截")
	}
	for _, target := range []int64{id, mini, future} {
		req := &pb.PlatformNoticePublish{ActorId: 1, Id: &target}
		if target == future {
			req.PublishedAtMs = &later
		}
		if _, err = publish.PublishPlatformNotice(req); err != nil {
			t.Fatal("发布", err)
		}
	}
	if _, err = NewUpdatePlatformNoticeLogic(ctx, s).UpdatePlatformNotice(&pb.PlatformNoticeEdit{ActorId: 1, Id: &id, Audience: "all", Title: "改写", Content: "不允许"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("发布后改写", err)
	}
	visible(id, true)
	visible(future, false)
	visible(mini, false)
	in := &pb.PlatformInboxTarget{ActorId: 2, Client: "web", Id: &mini}
	if _, err = read.MarkPlatformNoticeRead(in); status.Code(err) != codes.NotFound {
		t.Fatal("跨端已读", err)
	}
	in.Id = &id
	first, err := read.MarkPlatformNoticeRead(in)
	if err != nil || !first.Created {
		t.Fatal("首次阅读", err)
	}
	again, err := read.MarkPlatformNoticeRead(in)
	if err != nil || again.Created || first.ReadAtMs != again.ReadAtMs {
		t.Fatal("重复登记", err)
	}
	q.UnreadOnly = true
	visible(id, false)
	q.ActorId = 3
	visible(id, true)
	q.ActorId = 2
	q.Client = "mini"
	visible(id, true)
	visible(mini, true)
	in.Client = "mini"
	if v, err := read.MarkPlatformNoticeRead(in); err != nil || !v.Created {
		t.Fatal("入口未独立", err)
	}
	if _, err = NewWithdrawPlatformNoticeLogic(ctx, s).WithdrawPlatformNotice(&pb.PlatformNoticeTarget{ActorId: 1, Id: &id}); err != nil {
		t.Fatal(err)
	}
	q.UnreadOnly = false
	visible(id, false)
	if _, err = read.MarkPlatformNoticeRead(in); status.Code(err) != codes.NotFound {
		t.Fatal("撤回后继续阅读", err)
	}
	admin, err := NewListPlatformNoticesLogic(ctx, s).ListPlatformNotices(&pb.PlatformNoticeQuery{ActorId: 1, Status: "withdrawn", Page: 1, PageSize: 20, Keyword: "发布公告"})
	if err != nil || admin.Total != 1 || admin.Items[0].ReadCount != 2 {
		t.Fatal("撤回后未保留阅读", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE platform.sys_notice SET published_at=now()-interval '2 days',expires_at=now()-interval '1 day' WHERE id=$1`, mini); err != nil {
		t.Fatal(err)
	}
	visible(mini, false)
}
