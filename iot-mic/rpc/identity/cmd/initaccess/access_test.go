//go:build integration

package main

import (
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"testing"
)

// TestInitialize 在开发库事务内核验新账号、菜单和重复运行，所有测试写入始终回滚。
func TestInitialize(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("打开开发库失败")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("开启测试事务失败")
	}
	defer tx.Rollback()
	prior, err := LoadCredential(filePath)
	if err != nil {
		t.Fatal("本地凭据异常")
	}
	c, err := Initialize(ctx, tx, prior)
	if err != nil {
		t.Fatal("初始化或校验失败")
	}
	var pages, grants, deviceActions int
	err = tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM identity.visible_page WHERE client='web' AND user_id=$1),
 count(*),count(*) FILTER(WHERE p.code IN ('device.read','device.update','firmware.upgrade'))
 FROM identity.effective_role e JOIN identity.sys_role_permission rp ON (rp.client,rp.role_id)=(e.client,e.role_id)
 JOIN identity.sys_permission p ON (p.client,p.id)=(rp.client,rp.permission_id)
 WHERE e.client='web' AND e.user_id=$1 AND p.enabled`, c.UserID).Scan(&pages, &grants, &deviceActions)
	if err != nil || pages != 8 || grants != 37 || deviceActions != 0 {
		t.Fatal("管理员页面、动作或设备授权范围不符")
	}
	if again, err := Initialize(ctx, tx, &c); err != nil || again != c {
		t.Fatal("同一凭据重复执行必须只读复用")
	}
	wrong := c
	wrong.UserID++
	if _, err := Initialize(ctx, tx, &wrong); err == nil {
		t.Fatal("不能接管同名账号")
	}
	if _, err := Initialize(ctx, tx, nil); err == nil {
		t.Fatal("缺少原凭据不能重建同名账号")
	}
}
