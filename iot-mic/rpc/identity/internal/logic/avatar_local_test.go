package logic

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalAvatar 在开发库回滚事务内验证旧图私有、换图撤销、重复移除和资料保留。
func TestLocalAvatar(t *testing.T) {
	if os.Getenv("IOT_IDENTITY_AVATAR_TEST") != "1" {
		t.Skip("仅显式启用时使用开发库回滚事务")
	}
	t.Chdir("../../../..")
	t.Setenv("IOT_AVATAR_PUBLIC_URL", "https://images.example.invalid")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("头像测试事务不可用")
	}
	// 无论用例是否通过都回滚本次新建的账号和资料。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("头像测试事务回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}
	id := -newID()
	if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user(id,client,username,display_name,enabled)
		VALUES($1,'web',$2,'合成头像用户',true)`, id, rand.Text()); err != nil {
		t.Fatal("无法创建合成账号")
	}
	if err := requireAdminAction(ctx, tx, id, "account.view", "web"); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("无授权账号不应能操作头像 %v", adminError(err))
	}
	if _, err := readAvatar(ctx, tx, "mini", id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("跨入口查询应当失败")
	}
	if link, err := readAvatar(ctx, tx, "web", id); err != nil || link.ObjectKey != "" || link.AvatarUrl != "" {
		t.Fatal("未上传时应返回空键")
	}
	prefix := "avatars/web/" + strconv.FormatInt(id, 10) + "/"
	first, second := prefix+"0123456789abcdef0123456789abcdef", prefix+"abcdef0123456789abcdef0123456789"
	// 核对内部响应和脱敏审计差异，重复写入不能产生虚假变更。
	checkSave := func(key *string, wantKey string, changed bool) string {
		t.Helper()
		reply, err := saveAvatar(ctx, tx, id, "web", id, key)
		if err != nil || reply == nil || reply.ObjectKey != wantKey {
			t.Fatal("写入失败或对象键不符")
		}
		if !changed {
			if reply.Change != nil {
				t.Fatal("重复操作不应生成变更")
			}
			return reply.AvatarUrl
		}
		delta := reply.Change
		if delta == nil || !slices.Equal(delta.ChangedFields, []string{"avatar"}) ||
			len(delta.AddedIds)+len(delta.RemovedIds) != 0 || delta.Summary != "" {
			t.Fatal("审计只能记录头像字段发生变更")
		}
		return reply.AvatarUrl
	}
	checkSave(nil, "", false)
	legacy := prefix + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, err := tx.ExecContext(ctx, "INSERT INTO identity.sys_user_profile(id,client,user_id,avatar_key) VALUES ($1,'web',$2,$3)", newID(), id, legacy); err != nil {
		t.Fatal("准备旧头像失败")
	}
	if link, err := readAvatar(ctx, tx, "web", id); err != nil || link.ObjectKey != legacy || link.AvatarUrl != "" || checkSave(&legacy, legacy, false) != "" {
		t.Fatal("旧头像不得自动补发公开地址")
	}
	firstURL := checkSave(&first, first, true)
	firstToken, err := avatarkey.Token(firstURL)
	if err != nil || checkSave(&first, first, false) != firstURL {
		t.Fatal("重复绑定同一头像应保留原地址")
	}
	if ref, err := resolveAvatar(ctx, tx, firstToken); err != nil || ref.ObjectKey != first || ref.TargetId != id || ref.Client != "web" {
		t.Fatal("新地址未解析到指定账号的头像")
	}
	if _, err := tx.ExecContext(ctx, "UPDATE identity.sys_user_profile SET remark='保留备注',employee_no='001' WHERE user_id=$1", id); err != nil {
		t.Fatal("准备合成资料失败")
	}
	secondURL := checkSave(&second, second, true)
	secondToken, err := avatarkey.Token(secondURL)
	if err != nil || secondToken == firstToken {
		t.Fatal("换图必须生成独立令牌")
	}
	if _, err := resolveAvatar(ctx, tx, firstToken); status.Code(err) != codes.NotFound {
		t.Fatal("替换后旧地址仍可使用")
	}
	if link, err := readAvatar(ctx, tx, "web", id); err != nil || link.ObjectKey != second || link.AvatarUrl != secondURL {
		t.Fatal("替换后未读取到新键")
	}
	checkSave(nil, "", true)
	if _, err := resolveAvatar(ctx, tx, secondToken); status.Code(err) != codes.NotFound {
		t.Fatal("移除后原地址仍可使用")
	}
	checkSave(nil, "", false)
	var preserved bool
	if tx.QueryRowContext(ctx, `SELECT avatar_key IS NULL AND avatar_url IS NULL AND remark='保留备注' AND employee_no='001'
		FROM identity.sys_user_profile WHERE client='web' AND user_id=$1`, id).Scan(&preserved) != nil || !preserved {
		t.Fatal("仅头像引用应被解除，其他资料必须保留")
	}
}
