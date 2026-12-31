//go:build integration

package location

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// testChannel 只为事务内指定的合成设备提供固定结果，绝不访问外网。
type testChannel struct {
	id     int64
	calls  int
	checks int
	key    string
	err    error
}

// Locate 首次与第二次位置相离超过精度半径，后续按测试要求返回受控故障。
func (p *testChannel) Locate(_ context.Context, id int64, requestID, mode string) (*Fix, error) {
	if id != p.id || requestID == "" || mode != "cell" {
		return nil, errors.New("合成参数错误")
	}
	p.calls++
	x, y, r := 115.0+float64(p.calls), 22.5, 20.0
	return &Fix{Longitude: &x, Latitude: &y, AccuracyM: &r, CoordinateSystem: "WGS84", LocatedAt: time.Now().Unix() - 100 + int64(p.calls)}, p.err
}

// Lookup 只读回查最后一个指定请求，不增加定位次数。
func (p *testChannel) Lookup(_ context.Context, key string) (*Fix, error) {
	if key != p.key {
		return nil, errUnknown
	}
	p.checks++
	return nil, errRejected
}

// TestLocalLocation 仅在本机开发库的回滚事务中验证预算、日历、权限隔离和迁移复核。
func TestLocalLocation(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法连接本地开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法创建定位测试事务")
	}
	// 无论测试是否失败均撤销合成数据。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("合成定位数据未能回滚")
		}
	}()
	var database string
	if err = tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非本机目标开发库")
	}
	id, other, hidden := -idgen.Device(), -idgen.Device(), -idgen.Device()
	key := rand.Text()
	if _, err = tx.ExecContext(ctx, `INSERT INTO device.device(id,device_no,name) VALUES($1,$4,'一'),($2,$4||'B','二'),($3,$4||'C','三')`, id, other, hidden, key); err != nil {
		t.Fatal("合成设备失败")
	}
	a := &pb.DeviceAccess{ActorId: 21, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{id, other}}}}
	one := &pb.LocationDevice{Id: id, Access: a}
	channel := &testChannel{id: id}
	s := &Service{db: tx, provider: channel}
	on, off, limit := true, false, int32(3)
	before, err := s.GetLocationSetting(ctx, one)
	if err != nil || before.PolicyId != nil || before.Enabled {
		t.Fatal("未配置设备应可读取空设置")
	}
	policy, err := s.CreateLocationPolicy(ctx, &pb.LocationNewPolicy{Access: a, Name: key, QueryMode: "cell", Enabled: &off, IntervalDays: 2, MaxIntervalDays: 5, MonthlyLimit: &limit})
	if err != nil || policy.Id <= 0 {
		t.Fatal("创建合成策略失败", err)
	}
	tomorrow := time.Now().In(beijing).AddDate(0, 0, 1).Unix()
	input := &pb.LocationSet{Access: a, Id: id, Enabled: &on, PolicyId: policy.Id, NextAt: &tomorrow}
	if _, err = s.SetLocationSetting(ctx, input); err != nil {
		t.Fatal("设置失败", err)
	}
	invalid := time.Now().In(beijing).AddDate(0, 0, 6).Unix()
	input.NextAt = &invalid
	if _, err = s.SetLocationSetting(ctx, input); status.Code(err) != codes.InvalidArgument {
		t.Fatal("间隔不应超过策略上限")
	}
	// 仅推进本次合成设备的到期时刻。直接调用单设备调度分支，避免触碰任何已有计划。
	due := func() {
		t.Helper()
		if _, err := tx.ExecContext(ctx, "UPDATE device.location_setting SET next_at=clock_timestamp()-interval '10 seconds' WHERE device_id=$1", id); err != nil {
			t.Fatal("设置到期时间失败")
		}
	}
	due()
	if _, err = s.dispatch(ctx, id, nil, ""); !errors.Is(err, errInactive) || channel.calls != 0 {
		t.Fatal("总开关关闭不应执行")
	}
	update := &pb.LocationEditPolicy{Access: a, Id: policy.Id, Name: key, QueryMode: "cell", Enabled: &on, IntervalDays: 2, MaxIntervalDays: 5, MonthlyLimit: &limit}
	if _, err = s.UpdateLocationPolicy(ctx, update); err != nil {
		t.Fatal("更新策略失败", err)
	}
	input.NextAt = nil
	input.Enabled = &off
	if _, err = s.SetLocationSetting(ctx, input); err != nil {
		t.Fatal("关闭单机开关失败")
	}
	if _, err = s.dispatch(ctx, id, nil, ""); !errors.Is(err, errInactive) || channel.calls != 0 {
		t.Fatal("单机关闭不应执行")
	}
	input.Enabled = &on
	if _, err = s.SetLocationSetting(ctx, input); err != nil {
		t.Fatal("单机启用失败")
	}
	due()
	auto, err := s.dispatch(ctx, id, nil, "")
	if err != nil || auto.Status != "success" || auto.Source != "auto" || channel.calls != 1 || auto.FinishedAt == nil {
		t.Fatal("到期定位没有落库", err)
	}
	if _, err = s.dispatch(ctx, id, nil, ""); !errors.Is(err, errInactive) || channel.calls != 1 {
		t.Fatal("同次计划重复执行")
	}
	manual := &pb.LocationManual{Access: a, Id: id, RequestId: key}
	first, err := s.RequestLocation(ctx, manual)
	if err != nil || first.Status != "success" || channel.calls != 2 {
		t.Fatal("手动定位失败", err)
	}
	duplicate, err := s.RequestLocation(ctx, manual)
	if err != nil || duplicate.Id != first.Id || channel.calls != 2 {
		t.Fatal("手动幂等号未去重")
	}
	channel.err = errRejected
	manual.RequestId = key + "B"
	failed, err := s.RequestLocation(ctx, manual)
	if err != nil || failed.Status != "failed" || failed.Reason != "provider_rejected" || channel.calls != 3 {
		t.Fatal("明确失败未保留", err)
	}
	manual.RequestId = key + "C"
	if _, err = s.RequestLocation(ctx, manual); !errors.Is(err, errBudget) || channel.calls != 3 {
		t.Fatal("月额度用尽仍发起操作")
	}
	taskPage, err := s.ListLocationTasks(ctx, &pb.LocationTaskQuery{Access: a, Id: id, Page: 1, PageSize: 5})
	if err != nil || taskPage.Total != 3 || len(taskPage.Items) != 3 {
		t.Fatal("任务列表错误", err)
	}
	policyPage, err := s.ListLocationPolicies(ctx, &pb.LocationPage{Access: a, Page: 1, PageSize: 100})
	if err != nil || policyPage.Total < 1 {
		t.Fatal("策略分页失败", err)
	}
	for _, p := range policyPage.Items {
		if p.Id == policy.Id && p.MonthlyUsed != 3 {
			t.Fatal("用量未包含已失败请求")
		}
	}
	cal, err := s.GetLocationCalendar(ctx, one)
	if err != nil || len(cal.Days) != 90 || cal.Days[45].Date != cal.Today {
		t.Fatal("定位日历窗口错误", err)
	}
	var success, fail, plans int64
	for i, day := range cal.Days {
		success += day.Success
		fail += day.Failed
		plans += day.Planned
		if i > 45 && day.Success > 0 || i < 46 && day.Planned > 0 {
			t.Fatal("将历史与未来计划混在一起")
		}
	}
	if success != 2 || fail != 1 || plans == 0 {
		t.Fatalf("实际成功、失败、计划数为 %d、%d、%d", success, fail, plans)
	}
	latest, err := s.ListLatestLocations(ctx, &pb.LocationMapQuery{Access: a, Page: 1, PageSize: 20})
	if err != nil || latest.Total != 2 || len(latest.Items) != 2 {
		t.Fatal("可见设备数量不符", err)
	}
	for _, item := range latest.Items {
		if item.DeviceId == hidden || item.DeviceId == other && item.Point != nil || item.DeviceId == id && item.Point.GetLongitude() != 117 {
			t.Fatal("最新定位、空记录或权限过滤错误")
		}
	}
	review, err := s.ListLocationReviews(ctx, &pb.LocationReviewQuery{Access: a, Page: 1, PageSize: 20, Status: "pending"})
	if err != nil || review.Total != 1 || len(review.Items) != 1 || review.Items[0].DistanceM < 90000 || review.Items[0].Previous.LocatedAt >= review.Items[0].Current.LocatedAt {
		t.Fatal("位置变化证据不全", err)
	}
	decision := &pb.LocationDecision{Access: &pb.DeviceAccess{ActorId: 21}, Id: review.Items[0].Id, Status: "moved"}
	if _, err = s.DecideLocationReview(ctx, decision); status.Code(err) != codes.NotFound {
		t.Fatal("越权复核未拒绝")
	}
	decision.Access = a
	if _, err = s.DecideLocationReview(ctx, decision); err != nil {
		t.Fatal("复核失败", err)
	}
	if _, err = s.DecideLocationReview(ctx, decision); status.Code(err) != codes.NotFound {
		t.Fatal("已复核记录被覆盖")
	}
	limit = 5
	if _, err = s.UpdateLocationPolicy(ctx, update); err != nil {
		t.Fatal("额度调整失败")
	}
	channel.err = errUnknown
	pending, err := s.RequestLocation(ctx, manual)
	if err != nil || pending.Status != "running" || pending.Reason != "outcome_unknown" || pending.FinishedAt != nil {
		t.Fatal("未知结果被判定成功或失败", err)
	}
	due()
	if _, err = s.dispatch(ctx, id, nil, ""); !errors.Is(err, errBusy) || channel.calls != 4 {
		t.Fatal("未知结果仍被自动重发")
	}

	// 人工构造仅包含合成任务的过期时间窗口，不回查开发库的其他请求。
	if _, err = tx.ExecContext(ctx, "UPDATE device.location_task SET updated_at='1899-01-01' WHERE id=$1", pending.Id); err != nil {
		t.Fatal("设置合成请求过期失败")
	}
	cutoff := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	channel.key = manual.RequestId
	for range 2 {
		if err = s.reconcilePending(ctx, cutoff); err != nil {
			t.Fatal("未决结果回查失败", err)
		}
	}
	checked, err := s.RequestLocation(ctx, manual)
	if err != nil || checked.Id != pending.Id || checked.Status != "failed" || checked.FinishedAt == nil || channel.calls != 4 || channel.checks != 1 {
		t.Fatal("未决任务重复定位或结果不正确", err)
	}
}
