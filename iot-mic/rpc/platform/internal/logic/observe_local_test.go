//go:build integration

package logic

import (
	"crypto/rand"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"strings"
	"testing"
)

// TestLocalPlatformAudit 历史审计可能含不合规摘要，核对来源、过滤和不读取原文。
func TestLocalPlatformAudit(t *testing.T) {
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
	key := rand.Text()
	if _, err = tx.ExecContext(ctx, `INSERT INTO platform.sys_login_log(id,client,user_id,account_hint,source_network,result,request_id)
 VALUES($1,'web',0,'SECRET_LOGIN','192.0.2.7/32','success',$2),($3,'mini',NULL,'SECRET_HINT',NULL,'failure',$2)`, idgen.Platform(), key, idgen.Platform()); err != nil {
		t.Fatal(err)
	}
	reader := NewListPlatformLoginsLogic(ctx, s)
	var zero int64
	q := &pb.PlatformLoginQuery{ActorId: 1, Page: 1, PageSize: 20, RequestId: key, UserId: &zero}
	list, err := reader.ListPlatformLogins(q)
	if err != nil || list.GetTotal() != 1 || list.Items[0].SourceNetwork != "" || list.Items[0].UserId == nil {
		t.Fatal("用户或来源范围", err)
	}
	q.IncludeSource = true
	list, err = reader.ListPlatformLogins(q)
	if err != nil || list.Items[0].SourceNetwork != "192.0.2.0/24" || strings.Contains(list.String(), "SECRET") {
		t.Fatal("来源未脱敏")
	}
	q.UserId = nil
	q.Client = "mini"
	list, err = reader.ListPlatformLogins(q)
	if err != nil || list.Total != 1 || list.Items[0].UserId != nil {
		t.Fatal("未识别账号丢失")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO platform.sys_operation_log(id,client,user_id,device_id,action,resource_type,changed_fields,summary,result,request_id,reason_code)
 VALUES($1,'mini',0,0,'device.status','device',ARRAY['name','SECRET_FIELD'],'SECRET_SUMMARY','success',$2,'SECRET_REASON')`, idgen.Platform(), key); err != nil {
		t.Fatal(err)
	}
	op := NewListPlatformOperationsLogic(ctx, s)
	f := &pb.PlatformOperationQuery{ActorId: 1, Client: "mini", Page: 1, PageSize: 1, RequestId: key, DeviceId: &zero, Action: "device.status"}
	a, err := op.ListPlatformOperations(f)
	if err != nil || a.GetTotal() != 1 || a.Items[0].DeviceId == nil || a.Items[0].Summary == "" || strings.Contains(a.String(), "SECRET") {
		t.Fatal("设备筛选或摘要", err)
	}
	f.Page = 2
	a, err = op.ListPlatformOperations(f)
	if err != nil || a.Total != 1 || len(a.Items) != 0 {
		t.Fatal("空页丢失总数")
	}
	f.Page = 1
	until := int64(1)
	f.UntilMs = &until
	a, err = op.ListPlatformOperations(f)
	if err != nil || a.Total != 0 {
		t.Fatal("未按时间过滤")
	}
}
