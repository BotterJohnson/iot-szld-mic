package logic

import (
	"os"
	"strconv"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// TestLocalLoginAudit 使用本地开发库独立事务和合成 ID，所有测试记录均回滚。
func TestLocalLoginAudit(t *testing.T) {
	if os.Getenv("IOT_PLATFORM_AUDIT_TEST") != "1" {
		t.Skip("仅在显式启用时连接本地开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("开发库事务不可用")
	}
	// 确认回滚成功，禁止将测试记录持久化。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("事务回滚失败")
		}
	}()
	var database string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}
	sc := &svc.ServiceContext{DB: tx}
	user := idgen.Platform()
	request := strconv.FormatInt(user, 10)
	login := NewRecordLoginLogic(ctx, sc)
	if _, err := login.RecordLogin(&pb.RecordLoginRequest{UserId: &user, Result: "success", Source: "192.0.2.77", RequestId: request}); err != nil {
		t.Fatal(err)
	}
	var masked bool
	if err := tx.QueryRowContext(ctx, `select source_network = '192.0.2.0/24'::cidr AND account_hint IS NULL
        from platform.sys_login_log where client='web' and user_id=$1 and request_id=$2 and result='success'`, user, request).Scan(&masked); err != nil || !masked {
		t.Fatal("成功记录应只持久化网段")
	}

	if _, err := login.RecordLogin(&pb.RecordLoginRequest{Result: "failure", Source: "unknown", RequestId: request}); err != nil {
		t.Fatal(err)
	}
	var anonymous bool
	if err := tx.QueryRowContext(ctx, `SELECT user_id IS NULL AND source_network IS NULL FROM platform.sys_login_log
        WHERE request_id=$1 AND result='failure'`, request).Scan(&anonymous); err != nil || !anonymous {
		t.Fatal("未识别的登录失败不应绑定账号或无效来源")
	}

	if _, err := NewRecordLogoutLogic(ctx, sc).RecordLogout(&pb.RecordLogoutRequest{UserId: user, RequestId: request}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM platform.sys_operation_log WHERE client='web' AND user_id=$1
        AND request_id=$2 AND action='auth.logout' AND result='success' AND resource_type='session'`, user, request).Scan(&count); err != nil || count != 1 {
		t.Error("退出应独立写入一次操作审计")
	}

	for i := range 5 {
		if _, err := login.RecordLogin(&pb.RecordLoginRequest{UserId: &user, Result: "denied", Source: "2001:db8:abcd:1::cdef/128", RequestId: request + "-" + strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	other := idgen.Platform()
	if _, err := login.RecordLogin(&pb.RecordLoginRequest{UserId: &other, Result: "success", RequestId: request}); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO platform.sys_login_log(id,client,user_id,result) VALUES($1,'mini',$2,'success')`, idgen.Platform(), user); err != nil {
		t.Fatal("合成跨端记录失败")
	}
	for _, visible := range []bool{true, false} {
		reply, err := NewRecentLoginsLogic(ctx, sc).RecentLogins(&pb.RecentLoginsRequest{UserId: user, IncludeSource: visible})
		if err != nil || len(reply.GetItems()) != 5 {
			t.Fatal("只应返回当前 Web 用户最近五次登录")
		}
		want := ""
		if visible {
			want = "2001:db8:abcd:1::/64"
		}
		for _, item := range reply.Items {
			if item.Result != "denied" || item.SourceNetwork != want || item.OccurredAt <= 0 {
				t.Fatal("登录结果、网段权限或时间不符合预期")
			}
		}
	}
}
