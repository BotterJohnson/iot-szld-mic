//go:build integration

package logic

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strconv"
	"testing"
)

// TestLocalRhythmExecute 在回滚事务内发布合成版本，只把派生参数交给测试设备。
func TestLocalRhythmExecute(t *testing.T) {
	t.Chdir("../../../..")
	ctx := t.Context()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库不可用")
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("未能开启测试事务")
	}
	defer tx.Rollback()
	var isolated bool
	if tx.QueryRowContext(ctx, "SELECT current_database()='iot_szld_v2' AND NOT EXISTS(SELECT FROM rhythm.release_version WHERE status='published')").Scan(&isolated) != nil || !isolated {
		t.Skip("仅在无发布记录的开发库验证")
	}
	// 通过绑定变量插入当前事务独有的草稿和有序分段。
	insert := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// 避免与并行测试和历史主键冲突。
	next := func() int64 { return -idgen.Rhythm() }
	version, cat, mode, level := next(), next(), next(), next()
	code := strconv.FormatInt(idgen.Rhythm(), 10)
	insert("INSERT INTO rhythm.release_version(id,version,name) VALUES($1,$2,'执行测试')", version, code+".1")
	insert("INSERT INTO rhythm.category(id,code,revision,name) VALUES($1,$2,1,'分类')", cat, code)
	insert("INSERT INTO rhythm.release_category(id,release_id,category_id,category_code) VALUES($1,$2,$3,$4)", next(), version, cat, code)
	insert("INSERT INTO rhythm.mode(id,category_id,code,name) VALUES($1,$2,'m','模式')", mode, cat)
	insert("INSERT INTO rhythm.mode_model(id,category_id,mode_id,model_id) VALUES($1,$2,$3,0)", next(), cat, mode)
	insert("INSERT INTO rhythm.mode_capability(id,category_id,mode_id,capability_code) VALUES($1,$2,$3,'test_cap')", next(), cat, mode)
	insert("INSERT INTO rhythm.level(id,category_id,mode_id,code,name,static_rate) VALUES($1,$2,$3,'l','档位',7)", level, cat, mode)
	insert("INSERT INTO rhythm.segment(id,category_id,level_id,position,rate_tenths,duration_minutes) VALUES($1,$2,$3,1,40,3),($4,$2,$3,2,50,2)", next(), cat, level, next())
	// 合成型号和能力在本次测试中可用。
	store := model.ReleaseStore{Tx: tx, Validate: func(context.Context, []int64, []string, []string) error { return nil }}
	if _, err := store.Publish(ctx, version); err != nil {
		t.Fatal(err)
	}
	var id int64
	profile := &device.RhythmDeviceProfile{Capabilities: []string{"test_cap"}}
	g := &rhythmEndpoint{}
	req := &pb.RhythmSendRequest{Access: &pb.RhythmDeviceGrant{ActorId: 20, DeviceId: &id, Granted: true}, VersionId: &version, LevelId: &level, RequestId: "local-1"}
	// 复用正式下发逻辑，拒绝时不得触发测试设备。
	dispatch := func() (*pb.RhythmCommand, error) { return dispatchPublished(ctx, tx, g, profile, req) }
	catalog, err := catalogForDevice(ctx, tx, nil, profile, "invalid")
	if err != nil || len(catalog.Categories) != 0 || g.calls != 0 {
		t.Fatal("型号未知未隐藏或查询产生执行")
	}
	if _, err := dispatch(); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("未知型号放行")
	}
	profile.ModelId = &id
	profile.Capabilities = nil
	if _, err := dispatch(); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("缺少必需能力")
	}
	profile.Capabilities = []string{"test_cap"}
	req.VersionId = &id
	if _, err := dispatch(); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("未拦截过期版本")
	}
	req.VersionId = &version
	req.LevelId = &mode
	if _, err := dispatch(); status.Code(err) != codes.NotFound || g.calls != 0 {
		t.Fatal("非档位主键被执行")
	}
	req.LevelId = &level
	result, err := dispatch()
	if err != nil || result.Status != "queued" || g.calls != 1 || g.sent.Protocol != "09C6" || g.sent.StaticRate != 7 || g.sent.TotalMinutes != 5 || g.sent.PayloadHex != "" || g.sent.PrescriptionNo != 0 {
		t.Fatal("未按原始静态参数生成", err)
	}
	profile.Capabilities = append(profile.Capabilities, "dynamic_frequency")
	catalog, err = catalogForDevice(ctx, tx, nil, profile, "")
	if err != nil || catalog.VersionId != version || catalog.Protocol != "09CA" || len(catalog.Categories) != 1 || g.calls != 1 {
		t.Fatal("动态目录错误", err)
	}
	item := catalog.Categories[0].Modes[0].Levels[0]
	if item.NameEn != "档位" || item.StaticRate != 0 || item.TotalMinutes != 5 || len(item.PayloadHex) != 14 || item.PayloadHex[2:] != "010228033202" {
		t.Fatal("动态目录数据区错误")
	}
	req.RequestId = "local-2"
	result, err = dispatch()
	if err != nil || result.Protocol != "09CA" || g.calls != 2 || g.sent.PayloadHex != item.PayloadHex || g.sent.StaticRate != 0 || g.sent.PrescriptionNo != item.PrescriptionNo || g.sent.ExpectedModelId == nil || len(g.sent.ExpectedCapabilities) != 2 || len(g.sent.RequiredCapabilities) != 1 {
		t.Fatal("动态复核或数据区不一致", err)
	}
	g.mismatch = true
	if _, err := dispatch(); status.Code(err) != codes.Unavailable || g.calls != 3 {
		t.Fatal("无关回执或重复下发")
	}
}
