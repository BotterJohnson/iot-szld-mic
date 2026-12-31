package logic

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalRegister 仅在本机 V2 的独立事务验证自助注册、重名拒绝和停用账号登录，不持久化账号。
func TestLocalRegister(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_REGISTER_TEST") != "1" {
		t.Skip("仅在显式启用时使用开发库事务")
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
	// 所有读取、注册和登录均使用该事务，任一断言中断也要回滚。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("注册测试事务回滚失败")
		}
	}()
	var database string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}
	users := model.WebUsers{DB: tx}
	name := "m2_register_" + rand.Text()
	if _, _, err := users.Credentials(ctx, name); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("测试登录名已占用或无法核对")
	}
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	deps := &svc.ServiceContext{Users: users, Sessions: session.New(cache), Cache: cache}
	register := NewRegisterLogic(ctx, deps)
	plain := rand.Text()
	request := &pb.RegisterRequest{Username: name, Password: plain, Source: "192.0.2.3"}
	request.ChallengeId, request.Points = validChallenge(t, deps, "register", request.Source)
	reply, err := register.Register(request)
	if err != nil || !reply.GetPendingApproval() {
		t.Fatalf("应返回待审批状态 %v", err)
	}
	id, hash, err := users.Credentials(ctx, name)
	if err != nil || !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatal("账号未使用 Argon2id 保存密码")
	}
	var pending bool
	if err := tx.QueryRowContext(ctx, `SELECT NOT u.enabled
	    AND NOT EXISTS (SELECT 1 FROM identity.sys_user_role WHERE client='web' AND user_id=u.id)
	    AND NOT EXISTS (SELECT 1 FROM identity.sys_user_group WHERE client='web' AND user_id=u.id)
	    FROM identity.sys_user u WHERE u.client='web' AND u.id=$1`, id).Scan(&pending); err != nil || !pending {
		t.Fatal("自助账号应停用且无直接角色和用户组")
	}
	request.Username, request.Password = strings.ToUpper(name), rand.Text()
	request.ChallengeId, request.Points = validChallenge(t, deps, "register", request.Source)
	if _, err = register.Register(request); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("大小写重名未拒绝 %v", err)
	}
	if again, current, err := users.Credentials(ctx, name); err != nil || again != id || current != hash {
		t.Fatal("重复注册修改了原有账号")
	}
	signIn := &pb.LoginRequest{Username: name, Password: plain, Source: "192.0.2.3"}
	signIn.ChallengeId, signIn.Points = validChallenge(t, deps, "login", signIn.Source)
	login, err := NewLoginLogic(ctx, deps).Login(signIn)
	if err != nil || login.GetResult() != "denied" || login.GetSession() != nil {
		t.Fatalf("待审批账号不能登录 %v", err)
	}
}
