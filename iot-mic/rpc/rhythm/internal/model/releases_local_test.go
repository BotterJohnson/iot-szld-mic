//go:build integration

package model

import (
	"context"
	"crypto/rand"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalRhythmReleases 以隔离事务和内存 Redis 覆盖无效发布、默认切换、回退和缓存故障。
func TestLocalRhythmReleases(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启事务")
	}
	// 无论成功与否都清除本次测试记录。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("律动回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非目标库")
	}
	// 执行成功路径时报告首个失败位置。
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// 数据只在当前事务可见，库内已经有发布目录时跳过首发测试。
	exec := func(query string, args ...any) { t.Helper(); _, err := tx.ExecContext(ctx, query, args...); check(err) }
	var prior bool
	check(tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM rhythm.release_version WHERE status='published')").Scan(&prior))
	if prior {
		t.Skip("首发验证要求空白发布环境，禁止改动现有发布目录")
	}
	// 历史主键取负以避免假定只能使用正 ID。
	next := func() int64 { return -idgen.Rhythm() }
	a, b, c, cat, mode, level := next(), next(), next(), next(), next(), next()
	family := strconv.FormatInt(idgen.Rhythm(), 10)
	code := rand.Text()
	exec("INSERT INTO rhythm.release_version(id,version,name) VALUES($1,$2,'试验甲'),($3,$4,'试验乙'),($5,$6,'试验丙')", a, family+".9", b, family+".10", c, family+".12")
	server := miniredis.RunT(t)
	cache := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1, DialTimeout: 50 * time.Millisecond})
	defer cache.Close()
	allowed := false
	// 验证服务最终检查的是库内引用，不能用外部参数代替。
	validate := func(_ context.Context, models []int64, caps []string, files []string) error {
		if len(models) != 1 || models[0] != -2 || len(caps) != 1 || caps[0] != "sample_capability" || len(files) != 1 || files[0] != "71" {
			t.Fatal("未完整复核发布所需的型号、能力与媒体")
		}
		if !allowed {
			return status.Error(codes.FailedPrecondition, "引用停用")
		}
		return nil
	}
	store := ReleaseStore{Tx: tx, Validate: validate}
	// 结构约束失败时由保存点恢复，继续检查后续状态与首次发布时间。
	reject := func(call func() error) {
		t.Helper()
		exec("SAVEPOINT publish_reject")
		if call() == nil {
			t.Fatal("非法发布或状态变化未被拒绝")
		}
		exec("ROLLBACK TO SAVEPOINT publish_reject")
		exec("RELEASE SAVEPOINT publish_reject")
	}
	// 复用首发动作测试所有不完整目录。
	publish := func() error { _, err := store.Publish(ctx, a); return err }
	reject(publish)
	exec("INSERT INTO rhythm.category(id,code,revision,name,icon) VALUES($1,$2,1,'合成分类','71')", cat, code)
	// 第二版须在首发冻结后才能引用该分类。
	attach := func(id int64) {
		exec("INSERT INTO rhythm.release_category(id,release_id,category_id,category_code) VALUES($1,$2,$3,$4)", next(), id, cat, code)
	}
	attach(a)
	exec("INSERT INTO rhythm.mode(id,category_id,code,name) VALUES($1,$2,'m','模式')", mode, cat)
	exec("INSERT INTO rhythm.mode_model(id,category_id,mode_id,model_id) VALUES($1,$2,$3,-2)", next(), cat, mode)
	exec("INSERT INTO rhythm.mode_capability(id,category_id,mode_id,capability_code) VALUES($1,$2,$3,'sample_capability')", next(), cat, mode)
	exec("INSERT INTO rhythm.level(id,category_id,mode_id,code,name,static_rate) VALUES($1,$2,$3,'l','档位',30)", level, cat, mode)
	exec("INSERT INTO rhythm.segment(id,category_id,level_id,position,rate_tenths,duration_minutes) VALUES($1,$2,$3,2,50,2)", next(), cat, level)
	allowed = true
	reject(publish)
	exec("INSERT INTO rhythm.segment(id,category_id,level_id,position,rate_tenths,duration_minutes) VALUES($1,$2,$3,1,40,3)", next(), cat, level)
	allowed = false
	reject(publish)
	allowed = true
	first, err := store.Publish(ctx, a)
	check(err)
	if !first.IsDefault || first.Status != "published" {
		t.Fatal("首发必须产生默认版本")
	}
	// 另一连接不能越过尚未提交的首发事务抢占默认版。
	var concurrent bool
	check(db.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(hashtextextended('rhythm.release_version.publish',0))").Scan(&concurrent))
	if concurrent {
		t.Fatal("发布锁未覆盖整个事务")
	}
	// 已发布的档位不得原地修改。
	reject(func() error {
		_, err := tx.ExecContext(ctx, "UPDATE rhythm.level SET static_rate=45 WHERE id=$1", level)
		return err
	})
	// 发布目录不得删除已交付的分类引用。
	reject(func() error {
		_, err := tx.ExecContext(ctx, "DELETE FROM rhythm.release_category WHERE release_id=$1", a)
		return err
	})
	// 禁止直接停用默认版。
	reject(func() error { _, err := store.Disable(ctx, a); return err })
	// 草稿没有可回退的发布历史。
	reject(func() error { _, err := store.Rollback(ctx, c, nil); return err })
	attach(b)
	second, err := store.Publish(ctx, b)
	check(err)
	if second.IsDefault {
		t.Fatal("后发版本不得擅自替换默认版")
	}
	// 按实际 ID 获得对应冻结目录，缓存错误和断连也必须回源。
	selectVersion := func(raw string, want int64, def bool) *pb.RhythmVersionDetail {
		t.Helper()
		got, err := SelectPublished(ctx, tx, cache, raw)
		check(err)
		if got.Id != want || got.IsDefault != def || got.Status != "published" || len(got.Categories) != 1 || !got.Categories[0].Frozen || got.Categories[0].Modes[0].Levels[0].TotalMinutes != 5 {
			t.Fatal("选版或目录与数据库不一致")
		}
		return got
	}
	old := selectVersion("invalid", a, true)
	if old.PublishedAt == nil || old.Categories[0].NameEn != "合成分类" || old.Categories[0].Modes[0].NameEn != "模式" || old.Categories[0].Modes[0].Levels[0].NameEn != "档位" {
		t.Fatal("发布日或中英文回落有误")
	}
	selectVersion(family+".10.1", b, false)
	if !server.Exists(releaseKey(a)) || !server.Exists(releaseKey(b)) {
		t.Fatal("目录缓存必须按实际 ID 隔离")
	}
	check(server.Set(releaseKey(a), "broken"))
	selectVersion("", a, true)
	change, err := store.SetDefault(ctx, b)
	check(err)
	if change.GetPreviousDefaultId() != a {
		t.Fatal("默认版本前态不正确")
	}
	// 即使失效通知尚未到达，缓存也不能掩盖新的默认状态。
	selectVersion("", b, true)
	selectVersion(family+".9", a, false)
	disabled, err := store.Disable(ctx, a)
	check(err)
	if disabled.Status != "disabled" || disabled.IsDefault {
		t.Fatal("停用未生效")
	}
	selectVersion(family+".9", b, true)
	// 指定问题版本无效或恢复引用不可用时，不能丢失当前默认版。
	reject(func() error { _, err := store.Rollback(ctx, a, &c); return err })
	allowed = false
	// 恢复已停用版本时同样复核跨服务引用。
	reject(func() error { _, err := store.Rollback(ctx, a, &b); return err })
	allowed = true
	selectVersion("", b, true)
	moved, err := store.Rollback(ctx, a, &b)
	check(err)
	if !moved.IsDefault || moved.GetDisabledId() != b || moved.GetPreviousDefaultId() != b {
		t.Fatal("回退没有同时停用问题版本")
	}
	InvalidatePublished(ctx, cache, moved)
	if server.Exists(releaseKey(a)) || server.Exists(releaseKey(b)) {
		t.Fatal("变更涉及的缓存未失效")
	}
	restored := selectVersion(family+".10", a, true)
	if restored.GetPublishedAt() != old.GetPublishedAt() {
		t.Fatal("重新启用不得重写首次发布时间")
	}
	var count int
	check(tx.QueryRowContext(ctx, "SELECT count(*) FROM rhythm.release_version WHERE status='published' AND is_default").Scan(&count))
	if count != 1 {
		t.Fatal("切换后必须有唯一默认版本")
	}
	check(server.Set(releaseKey(a), "bad"))
	_, err = RefreshPublished(ctx, tx, cache, a)
	check(err)
	if server.TTL(releaseKey(a)) <= 0 {
		t.Fatal("手动刷新应重建有过期时间的缓存")
	}
	if _, err = RefreshPublished(ctx, tx, cache, b); err == nil {
		t.Fatal("不能刷新已停用版本")
	}
	server.SetError("ERR SECRET_REDIS")
	selectVersion("", a, true)
	if _, err = RefreshPublished(ctx, tx, cache, a); status.Code(err) != codes.Unavailable || strings.Contains(err.Error(), "SECRET_REDIS") {
		t.Fatal("缓存不可用时手动刷新不得伪报成功")
	}
}
