package logic

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// menuTestTx 只在本机 V2 库建立回滚事务，所有测试数据随断言结束一起撤销。
func menuTestTx(t *testing.T) *sql.Tx {
	t.Helper()
	if os.Getenv("IOT_IDENTITY_MENU_TEST") != "1" {
		t.Skip("仅在显式开启时使用开发库事务")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库配置不可用")
	}
	// 回滚完成后释放测试连接池。
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("开发库事务不可用")
	}
	// 无论断言是否失败，都不持久化合成数据。
	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil {
			t.Error("菜单事务回滚失败")
		}
	})
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}
	return tx
}

// TestLocalMenuTree 覆盖自引用、间接环、跨端、错误父类型及合法移动。
func TestLocalMenuTree(t *testing.T) {
	tx := menuTestTx(t)
	ctx := t.Context()
	root, child, leaf, page := idgen.Identity(), idgen.Identity(), idgen.Identity(), idgen.Identity()
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_menu(id,client,parent_id,code,title,kind,route) VALUES
 ($1,'web',NULL,$5,'根','directory',NULL),($2,'web',$1,$6,'子','directory',NULL),
 ($3,'web',$2,$7,'孙','directory',NULL),($4,'web',$1,$8,'页面','page','/test')`, root, child, leaf, page, rand.Text(), rand.Text(), rand.Text(), rand.Text())
	if err != nil {
		t.Fatal("构造测试菜单失败")
	}
	for _, parent := range []int64{root, leaf, page} {
		if err := validateMenuParent(ctx, tx, "web", root, &parent); status.Code(err) != codes.InvalidArgument {
			t.Errorf("非法上级未拒绝 %v", err)
		}
	}
	if err := validateMenuParent(ctx, tx, "mini", leaf, &root); status.Code(err) != codes.InvalidArgument {
		t.Error("跨端父目录未拒绝")
	}
	if err := validateMenuParent(ctx, tx, "web", leaf, &page); status.Code(err) != codes.InvalidArgument {
		t.Error("页面不可作为父目录")
	}
	if err := validateMenuParent(ctx, tx, "web", leaf, &root); err != nil {
		t.Error("同端目录下应可移动")
	}
	if err := validateMenuParent(ctx, tx, "web", leaf, nil); err != nil {
		t.Error("应允许移动到根级")
	}
}

// TestLocalMenuGrants 验证角色和页面的独立授权、越权拦截、菜单停用与即时撤权。
func TestLocalMenuGrants(t *testing.T) {
	tx := menuTestTx(t)
	ctx := t.Context()
	actor, user, role, source, action, other := newID(), newID(), newID(), newID(), newID(), newID()
	// 只新建本事务合成的账号和角色，避免依赖任何已有管理员。
	exec := func(stmt string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatal("建立菜单测试数据失败")
		}
	}
	exec(`INSERT INTO identity.sys_user(id,client,username,display_name,enabled,password_hash) VALUES
 ($1,'web',$3,'操作者',true,'test-only'),($2,'web',$4,'测试用户',true,NULL)`, actor, user, rand.Text(), rand.Text())
	exec(`INSERT INTO identity.sys_role(id,client,code,name,enabled) VALUES
 ($1,'web',$3,'授权者',true),($2,'web',$4,'测试角色',true)`, source, role, rand.Text(), rand.Text())
	exec(`INSERT INTO identity.sys_user_role(id,client,user_id,role_id) VALUES
 ($1,'web',$2,$3),($4,'web',$5,$6)`, newID(), actor, source, newID(), user, role)
	exec(`INSERT INTO identity.sys_permission(id,client,code,name,resource,action,enabled) VALUES
 ($1,'web',$3::text||'.read','测试动作',$3,'read',true),($2,'web',$4::text||'.update','其他动作',$4,'update',true)`, action, other, rand.Text(), rand.Text())
	exec(`INSERT INTO identity.sys_role_permission(id,client,role_id,permission_id) VALUES ($1,'web',$2,$3)`, newID(), source, action)
	page := newID()
	req := &pb.MenuAdminCreateMenuRequest{ActorId: actor, Client: "web", Code: rand.Text(), Title: "测试页", Kind: "page", Route: "/menu-test"}
	if err := insertMenu(ctx, tx, page, req); err != nil {
		t.Fatalf("创建菜单失败 %v", err)
	}
	order := int32(0)
	update := &pb.MenuAdminUpdateMenuRequest{ActorId: actor, Client: "web", Id: page, Title: "新标题", Route: req.Route, SortOrder: &order}
	first, err := editMenu(ctx, tx, update)
	if err != nil || len(first.ChangedFields) != 1 || first.ChangedFields[0] != "title" {
		t.Fatalf("应只记录标题变化 %v", err)
	}
	again, err := editMenu(ctx, tx, update)
	if err != nil || len(again.ChangedFields) != 0 {
		t.Fatalf("相同菜单内容不应重复记录变化 %v", err)
	}
	// 比较同一事务中的实时授权，菜单只控制页面入口。
	assertAccess := func(wantPage, wantAction int) {
		t.Helper()
		p, err := (model.WebUsers{DB: tx}).Profile(ctx, user)
		if err != nil || len(p.Menus) != wantPage || len(p.Permissions) != wantAction {
			t.Fatalf("菜单或接口授权结果不符，期望 %d/%d", wantPage, wantAction)
		}
	}
	// 每一步都经由实际授权关系替换入口，检查回读及增删差异。
	replace := func(relation menuRelation, owner, target int64) {
		t.Helper()
		change, err := relation.replace(ctx, tx, actor, "web", owner, []int64{target})
		if err != nil || len(change.AddedIds) != 1 || change.AddedIds[0] != target {
			t.Fatalf("替换授权失败 %v", err)
		}
		ids, err := relation.read(ctx, tx, "web", owner)
		if err != nil || len(ids) != 1 || ids[0] != target {
			t.Fatal("回读授权错误")
		}
	}
	replace(menuRequirements, page, action)
	replace(roleEntries, role, page)
	assertAccess(0, 0)
	replace(roleActions, role, action)
	assertAccess(0, 1)
	if _, err := setMenuEnabled(ctx, tx, actor, "web", page, true); err != nil {
		t.Fatal(err)
	}
	assertAccess(1, 1)
	if _, err := roleActions.replace(ctx, tx, actor, "web", role, []int64{action, action}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("重复编号未拒绝")
	}
	if _, err := roleActions.replace(ctx, tx, actor, "web", role, []int64{other}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("授予不持有的动作未拒绝 %v", err)
	}
	assertAccess(1, 1)
	if _, err := setMenuEnabled(ctx, tx, actor, "web", page, false); err != nil {
		t.Fatal(err)
	}
	assertAccess(0, 1)
	change, err := roleActions.replace(ctx, tx, actor, "web", role, nil)
	if err != nil || len(change.RemovedIds) != 1 || change.RemovedIds[0] != action {
		t.Fatalf("清空角色动作失败 %v", err)
	}
	assertAccess(0, 0)
}
