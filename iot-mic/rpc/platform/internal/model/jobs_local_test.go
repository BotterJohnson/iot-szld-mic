//go:build integration

package model

import (
	"context"
	"crypto/rand"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// jobTestTx 仅在目标开发库中创建可回滚事务，避免计划、执行和清理记录持久化。
func jobTestTx(t *testing.T) *sql.Tx {
	t.Helper()
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	// 关闭用例独享的连接池。
	t.Cleanup(func() {
		db.Close()
	})
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 失败路径也回滚本次任务与合成日志。
	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil {
			t.Error("测试事务回滚失败")
		}
	})
	var dbname string
	if err := tx.QueryRow("SELECT current_database()").Scan(&dbname); err != nil || dbname != "iot_szld_v2" {
		t.Fatal("非目标库")
	}
	return tx
}

// TestLocalPlatformJobs 验证默认停用、启停复查、请求去重、重叠策略、超时恢复以及重试尝试。
func TestLocalPlatformJobs(t *testing.T) {
	tx := jobTestTx(t)
	s := JobStore{Tx: tx}
	ctx := t.Context()
	// 合成数据的首次失败即停止，不回显业务输入。
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// 调整测试时刻和模拟遗留任务状态，不调用外部处理器。
	exec := func(q string, args ...any) { t.Helper(); _, err := tx.Exec(q, args...); check(err) }
	in := &pb.JobCreate{ActorId: 7, Code: "test." + strings.ToLower(rand.Text()), Name: "合成任务", HandlerKey: "arbitrary", CronExpr: "* * * * *", TimeoutSeconds: proto.Int32(10), MaxRetries: proto.Int32(1), RetryDelaySeconds: proto.Int32(2)}
	if _, err := s.Create(ctx, in); status.Code(err) != codes.InvalidArgument {
		t.Fatal("未登记处理器")
	}
	in.HandlerKey = "platform.purge_expired"
	if _, err := s.Create(ctx, in); status.Code(err) != codes.PermissionDenied {
		t.Fatal("任务维护权限不得代替清理权限")
	}
	in.HandlerKey = "platform.audit_counts"
	result, err := s.Create(ctx, in)
	check(err)
	id := result.Id
	page, err := s.List(ctx, &pb.JobPage{Keyword: in.Code, Page: 1, PageSize: 2})
	check(err)
	if page.Total != 1 || page.Items[0].Enabled || page.Items[0].NextRunAt != nil || page.Items[0].Timezone != "Asia/Shanghai" {
		t.Fatal("默认状态错误")
	}
	req := &pb.JobTrigger{ActorId: 7, Id: &id, RequestId: "manual.1"}
	if _, err := s.Trigger(ctx, req); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("停用任务不允许执行")
	}
	sw := &pb.JobSwitch{ActorId: 7, Id: &id, Enabled: proto.Bool(true)}
	exec("UPDATE platform.sys_job SET cron_expr='0 25 * * *' WHERE id=$1", id)
	if _, err := s.Switch(ctx, sw); err == nil {
		t.Fatal("不合法历史规则不得启用")
	}
	exec("UPDATE platform.sys_job SET cron_expr='* * * * *' WHERE id=$1", id)
	_, err = s.Switch(ctx, sw)
	check(err)
	first, err := s.Trigger(ctx, req)
	check(err)
	duplicate, err := s.Trigger(ctx, req)
	check(err)
	if !first.Created || first.Status != "queued" || duplicate.Id != first.Id || duplicate.Created || strings.Contains(first.RunKey, "manual.1") {
		t.Fatal("幂等触发或运行号摘要错误")
	}
	claim, err := s.ClaimJob(ctx, id)
	check(err)
	if claim == nil || claim.LogID != first.Id {
		t.Fatal("取出触发错误")
	}
	req.RequestId = "manual.2"
	skipped, err := s.Trigger(ctx, req)
	check(err)
	if skipped.Status != "skipped" {
		t.Fatal("重叠触发应记为跳过")
	}
	if next, err := s.ClaimJob(ctx, id); err != nil || next != nil {
		t.Fatal("运行中再次领取")
	}
	exec("UPDATE platform.sys_job_log SET started_at=clock_timestamp()-interval '60 seconds' WHERE id=$1", first.Id)
	if next, err := s.ClaimJob(ctx, id); err != nil || next != nil {
		t.Fatal("过期 running 需恢复且不得提前重试", err)
	}
	logs, err := s.Logs(ctx, &pb.JobLogPage{Page: 1, PageSize: 5, JobId: &id, RunKey: first.RunKey})
	check(err)
	if logs.Total != 2 || logs.Items[0].Attempt != 2 || logs.Items[0].Status != "queued" || logs.Items[1].Status != "timeout" {
		t.Fatal("超时后未记录同批重试")
	}
	// 首次尝试按保留期清理后，其余尝试仍应阻止同一请求重新登记。
	exec("DELETE FROM platform.sys_job_log WHERE id=$1", first.Id)
	req.RequestId = "manual.1"
	afterCleanup, err := s.Trigger(ctx, req)
	check(err)
	if afterCleanup.Created || afterCleanup.Id != logs.Items[0].Id {
		t.Fatal("仅清理首次尝试不应丢失整次触发的幂等性")
	}
	exec("UPDATE platform.sys_job_log SET scheduled_at=clock_timestamp()-interval '1 second' WHERE id=$1", logs.Items[0].Id)
	retry, err := s.ClaimJob(ctx, id)
	check(err)
	if retry == nil {
		t.Fatal("未领取到期重试")
	}
	check(s.ExecuteJob(ctx, retry))
	if err := s.ExecuteJob(ctx, claim); err == nil {
		t.Fatal("过期尝试不能重复产生副作用")
	}
	sw.Enabled = proto.Bool(false)
	_, err = s.Switch(ctx, sw)
	check(err)
	edit := &pb.JobUpdate{ActorId: 7, Id: &id, Name: "改用排队", HandlerKey: in.HandlerKey, CronExpr: "*/5 * * * *", OverlapPolicy: "queue"}
	_, err = s.Update(ctx, edit)
	check(err)
	sw.Enabled = proto.Bool(true)
	_, err = s.Switch(ctx, sw)
	check(err)
	exec("UPDATE platform.sys_job SET next_run_at=clock_timestamp()-interval '1 minute' WHERE id=$1", id)
	timed, err := s.ClaimJob(ctx, id)
	check(err)
	if timed == nil {
		t.Fatal("没有调度到期任务")
	}
	req.RequestId = "manual.3"
	queued, err := s.Trigger(ctx, req)
	check(err)
	if queued.Status != "queued" {
		t.Fatal("重叠任务未排队")
	}
	sw.Enabled = proto.Bool(false)
	_, err = s.Switch(ctx, sw)
	check(err)
	check(s.FailJob(ctx, timed, false))
	logs, err = s.Logs(ctx, &pb.JobLogPage{Page: 1, PageSize: 2, RunKey: queued.RunKey, JobId: &id})
	check(err)
	if logs.Total != 1 || logs.Items[0].Status != "skipped" {
		t.Fatal("停用后待执行记录应关闭")
	}
}

// TestLocalPlatformRetention 只设置尚无期限的终态记录，显式清理必须跳过未到期、运行及排队记录。
func TestLocalPlatformRetention(t *testing.T) {
	tx := jobTestTx(t)
	ctx := t.Context()
	s := JobStore{Tx: tx}
	// 该用例会试清理多类日志，仅在空白隔离库运行。
	var empty bool
	if err := tx.QueryRow("SELECT NOT EXISTS (SELECT FROM platform.sys_login_log) AND NOT EXISTS(SELECT FROM platform.sys_operation_log) AND NOT EXISTS(SELECT FROM platform.sys_job_log)").Scan(&empty); err != nil {
		t.Fatal(err)
	}
	if !empty {
		t.Skip("日志清理测试需要空库")
	}
	// 插入已过期和未到期的合成日志。
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	jobID := idgen.Platform()
	exec("INSERT INTO platform.sys_job(id,code,name,handler_key,cron_expr) VALUES($1,$2,'测试','platform.audit_counts','* * * * *')", jobID, "ret."+strings.ToLower(rand.Text()))
	exec("INSERT INTO platform.sys_job_log(id,job_id,run_key,status,started_at) VALUES($1,$2,'active','running',now()),($3,$2,'queued','queued',NULL)", idgen.Platform(), jobID, idgen.Platform())
	for _, age := range []int{50, 40, 3} {
		at := time.Now().AddDate(0, 0, -age)
		exec("INSERT INTO platform.sys_login_log(id,client,result,occurred_at) VALUES($1,'web','failure',$2)", idgen.Platform(), at)
		exec("INSERT INTO platform.sys_operation_log(id,client,user_id,action,resource_type,result,occurred_at) VALUES($1,'web',7,'sample','test','success',$2)", idgen.Platform(), at)
		exec("INSERT INTO platform.sys_job_log(id,job_id,run_key,status,started_at,finished_at,summary) VALUES($1,$2,$3,'success',$4,$4,'SECRET_RAW')", idgen.Platform(), jobID, rand.Text(), at)
	}
	for _, kind := range []string{"login", "operation", "job"} {
		preview, err := s.Preview(ctx, &pb.RetentionQuery{Kind: kind, Days: 30})
		if err != nil || preview.Unset != 3 || preview.WouldExpire != 2 || preview.Expired != 0 {
			t.Fatal("预览不符", kind, err)
		}
		n, err := s.Apply(ctx, &pb.RetentionApply{Kind: kind, Days: 30, Confirmed: true, Limit: 3})
		if err != nil || n.Affected != 3 {
			t.Fatal("保留期限未设置", kind, err)
		}
		n, err = s.Apply(ctx, &pb.RetentionApply{Kind: kind, Days: 1, Confirmed: true, Limit: 3})
		if err != nil || n.Affected != 0 {
			t.Fatal("不得覆盖既有期限")
		}
		n, err = s.Purge(ctx, &pb.RetentionPurge{Kind: kind, Confirmed: true, Limit: 1})
		if err != nil || n.Affected != 1 {
			t.Fatal("超出批次", kind, err)
		}
		n, err = s.Purge(ctx, &pb.RetentionPurge{Kind: kind, Confirmed: true, Limit: 5})
		if err != nil || n.Affected != 1 {
			t.Fatal("不应删除未到期记录", kind, err)
		}
	}
	logs, err := s.Logs(ctx, &pb.JobLogPage{Page: 1, PageSize: 10, JobId: &jobID})
	if err != nil || logs.Total != 3 {
		t.Fatal("排队或运行记录被清理", err)
	}
	for _, row := range logs.Items {
		if row.Summary != "" || row.Status != "success" && row.ExpiresAt != nil {
			t.Fatal("日志原文泄漏或未完成记录被赋期限")
		}
	}
}
