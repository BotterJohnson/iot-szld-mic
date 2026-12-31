//go:build integration

package jobs

import (
	"context"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
)

// TestLocalPlatformWorker 使用同一回滚事务验证调度扫描、领取和真实的安全处理器。
func TestLocalPlatformWorker(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var empty bool
	if err := tx.QueryRow("SELECT current_database()='iot_szld_v2' AND NOT EXISTS (SELECT FROM platform.sys_job) AND NOT EXISTS(SELECT FROM platform.sys_login_log) AND NOT EXISTS(SELECT FROM platform.sys_operation_log)").Scan(&empty); err != nil || !empty {
		t.Skip("任务调度测试仅在空白开发库运行")
	}
	s := &svc.ServiceContext{DB: tx}
	id := idgen.Platform()
	_, err = tx.Exec(`INSERT INTO platform.sys_job(id,name,code,handler_key,cron_expr,enabled,next_run_at)
 VALUES($1,'统计',$2,'platform.audit_counts','* * * * *',true,clock_timestamp()-interval '5 minutes')`, id, "worker."+strings.ToLower(rand.Text()))
	if err != nil {
		t.Fatal(err)
	}
	found, err := due(ctx, s)
	if err != nil || len(found) != 1 || found[0] != id {
		t.Fatal("未发现到期任务", err)
	}
	run(ctx, s, id)
	var state, summary string
	if err = tx.QueryRow("SELECT status,summary FROM platform.sys_job_log WHERE job_id=$1", id).Scan(&state, &summary); err != nil || state != "success" || !strings.HasPrefix(summary, "登录") {
		t.Fatal("未记录任务处理结果", err)
	}
	_, err = tx.Exec("UPDATE platform.sys_job SET handler_key='platform.purge_expired',next_run_at=clock_timestamp()-interval '1 minute' WHERE id=$1", id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec("INSERT INTO platform.sys_login_log(id,client,result,occurred_at,expires_at) VALUES($1,'web','failure',now()-interval '3 days',now()-interval '2 days')", id)
	if err != nil {
		t.Fatal(err)
	}
	run(ctx, s, id)
	var exists bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT FROM platform.sys_login_log WHERE id=$1)", id).Scan(&exists); err != nil || exists {
		t.Fatal("已到期日志未按批清理", err)
	}
}

// TestWorkerStop 启动后允许重复停止，取消时不得继续领取任务。
func TestWorkerStop(t *testing.T) {
	cancel := Start(&svc.ServiceContext{})
	done := make(chan struct{})
	// 在独立协程内验证关闭不会阻塞。
	go func() { cancel(); cancel(); close(done) }()
	select {
	case <-time.After(2 * time.Second):
		t.Fatal("无法停止调度器")
	case <-done:
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := due(ctx, nil); err == nil {
		t.Fatal("调度器缺少服务连接")
	}
}
