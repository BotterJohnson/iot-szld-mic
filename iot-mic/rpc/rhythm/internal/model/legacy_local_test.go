//go:build integration

package model

import (
	"crypto/rand"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestLocalLegacyRhythm 在本地事务中核对排序、停用与编码唯一性，退出时不保留样本。
func TestLocalLegacyRhythm(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法启动事务")
	}
	// 中途失败也撤销本次测试记录。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("事务回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	prefix := rand.Text()
	// 每次写入均走完整行锁、判重和变更摘要逻辑。
	save := func(kind LegacyKind, id *int64, row LegacyEntry) (int64, []string) {
		t.Helper()
		saved, changed, err := LegacySave(ctx, tx, kind, id, row)
		if err != nil || id != nil && saved != *id || id == nil && saved <= 0 {
			t.Fatal("目录写入失败", err)
		}
		return saved, changed
	}
	// 用保存点局部撤销数据库约束错误，让后续检查共用相同事务。
	duplicate := func(kind LegacyKind, row LegacyEntry) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, "SAVEPOINT legacy_dupe"); err != nil {
			t.Fatal(err)
		}
		_, _, err := LegacySave(ctx, tx, kind, nil, row)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "23505" {
			t.Fatal("重复编码错误分类不正确", err)
		}
		if _, err := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT legacy_dupe"); err != nil {
			t.Fatal(err)
		}
	}
	// 分页统计与明细需共享范围，不能因空页丢失总数。
	list := func(kind LegacyKind, f LegacyFilter, want int64) []LegacyEntry {
		t.Helper()
		rows, total, err := LegacyList(ctx, tx, kind, f)
		if err != nil || total != want {
			t.Fatal("分页过滤结果错误", total, err)
		}
		return rows
	}
	zero := int32(0)
	f := LegacyFilter{Keyword: prefix, Page: 1, PageSize: 20}
	m := LegacyEntry{Code: prefix + "-1", Name: "独立模式", Enabled: true, ProtocolValue: 3, Rate: &zero, DurationMinutes: 5}
	first, _ := save(LegacyMode, nil, m)
	duplicate(LegacyMode, m)
	m.Code = prefix + "-2"
	m.SortOrder = -1
	second, _ := save(LegacyMode, nil, m)
	modes := list(LegacyMode, f, 2)
	if len(modes) != 2 || modes[0].ID != second || modes[1].ID != first || modes[0].ProtocolValue != 3 || modes[0].Rate == nil || *modes[0].Rate != 0 {
		t.Fatal("模式排序或协议值丢失")
	}
	var before, after time.Time
	if err := tx.QueryRowContext(ctx, "SELECT updated_at FROM rhythm.device_mode WHERE id=$1", second).Scan(&before); err != nil {
		t.Fatal(err)
	}
	m.Code = ""
	if _, changed := save(LegacyMode, &second, m); len(changed) != 0 {
		t.Fatal("重复写入虚报变更")
	}
	if err := tx.QueryRowContext(ctx, "SELECT updated_at FROM rhythm.device_mode WHERE id=$1", second).Scan(&after); err != nil || !before.Equal(after) {
		t.Fatal("重复写入不应刷新时间")
	}
	m.Name = "修改模式"
	m.Enabled = false
	if _, changed := save(LegacyMode, &second, m); !slices.Equal(changed, []string{"name", "enabled"}) {
		t.Fatal("更新摘要错误")
	}
	f.Enabled = &m.Enabled
	if got := list(LegacyMode, f, 1); len(got) != 1 || got[0].ID != second || got[0].Code != prefix+"-2" {
		t.Fatal("模式状态或编码错误")
	}
	f.Enabled = nil
	f.Page = 2
	if len(list(LegacyMode, f, 2)) != 0 {
		t.Fatal("超出页码应返回空页")
	}
	f.Page = 1
	g := LegacyEntry{Code: prefix + "-g1", Name: "一级", Enabled: true, SortOrder: 20}
	a, _ := save(LegacyGroup, nil, g)
	duplicate(LegacyGroup, g)
	g.Code = prefix + "-g2"
	g.SortOrder = 10
	g.Rate = &zero
	b, _ := save(LegacyGroup, nil, g)
	groups := list(LegacyGroup, f, 2)
	if len(groups) != 2 || groups[0].ID != b || groups[0].Rate == nil || groups[1].Rate != nil {
		t.Fatal("分类排序或可空频率错误")
	}
	v := int32(45)
	rx := LegacyEntry{Code: prefix + "-same", GroupID: &a, Name: "二级", NameEn: "Test", ProtocolValue: 8, Rate: &v, DurationMinutes: 17, Enabled: true}
	save(LegacyRx, nil, rx)
	duplicate(LegacyRx, rx)
	rx.GroupID = &b
	item, _ := save(LegacyRx, nil, rx)
	items := list(LegacyRx, f, 2)
	if len(items) != 2 || items[0].ID != item || *items[0].GroupID != b || items[0].ProtocolValue != 8 || *items[0].Rate != 45 || items[0].DurationMinutes != 17 {
		t.Fatal("分级顺序、模式、频率或时间错误")
	}
	g.Code = ""
	g.Enabled = false
	save(LegacyGroup, &b, g)
	f.GroupID = &b
	if got := list(LegacyRx, f, 1); len(got) != 1 || got[0].GroupEnabled || !got[0].Enabled {
		t.Fatal("停用分组不改写下级处方")
	}
	rx.Code = prefix + "-new"
	if _, _, err := LegacySave(ctx, tx, LegacyRx, nil, rx); !errors.Is(err, ErrLegacyGroup) {
		t.Fatal("不得绑定停用的处方分类")
	}
	rx.Code = ""
	rx.Enabled = false
	save(LegacyRx, &item, rx)
	rx.Enabled = true
	if _, _, err := LegacySave(ctx, tx, LegacyRx, &item, rx); !errors.Is(err, ErrLegacyGroup) {
		t.Fatal("不应在停用分组下启用处方")
	}
	// 即使另一个表恰好有这个编号，处方也不能指向档位或独立模式。
	other := -idgen.Rhythm()
	if _, err := tx.ExecContext(ctx, "INSERT INTO rhythm.device_mode(id,code,name,protocol_value,rate,duration_minutes) VALUES($1,$2,'旧模式',1,0,1)", other, rand.Text()); err != nil {
		t.Fatal(err)
	}
	rx.GroupID = &other
	if _, _, err := LegacySave(ctx, tx, LegacyRx, &item, rx); !errors.Is(err, ErrLegacyGroup) {
		t.Fatal("不能用独立模式主键代替处方分类主键")
	}
}
