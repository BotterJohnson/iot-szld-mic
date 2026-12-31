//go:build integration

package model

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// TestLocalOperations 验证可信上报、使用时段、命令去重和故障状态机，所有写入事务回滚。
func TestLocalOperations(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法创建测试事务")
	}
	// 断言中途失败时也必须清空本次测试样本。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("回滚失败")
		}
	}()
	var database string
	if err = tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	id, key := -idgen.Device(), rand.Text()
	if _, err = tx.ExecContext(ctx, "INSERT INTO device.device(id,device_no,name) VALUES($1,$2,'合成运维样机')", id, key); err != nil {
		t.Fatal("设备建档失败")
	}
	o := Operations{Tx: tx}
	testOpsEvents(t, o, id, key)
	testOpsCleanup(t, o, id)
	testOpsOtaSampling(t, o, id, key)
	testOpsCommands(t, o, id, key)
	testOpsRepairs(t, o, id)
}

// testOpsEvents 核对独立事件时钟、同毫秒顺序、真实心跳间隔及未知区间。
func testOpsEvents(t *testing.T, o Operations, id int64, no string) {
	ctx := t.Context()
	start := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	access := &pb.DeviceAccess{ActorId: 1, Scopes: []*pb.GrantDeviceScope{{All: true, ReadableFields: []string{"running_state", "last_heartbeat_at", "firmware_version", "hardware_code"}}}}
	got, err := o.Snapshot(ctx, access, id)
	if err != nil || got.GetReported() || got.GetConnectivity() != "unknown" {
		t.Fatal("未上报应显示未知")
	}
	// 每次提交不同的上报类型，用固定时间校验是否生效。
	record := func(offset time.Duration, heartbeat bool, state *pb.OpsRunState, expected bool) {
		t.Helper()
		event := OpsEvent{No: no, At: start.Add(offset), State: state, SampleInterval: 5 * time.Minute, Retention: 24 * time.Hour}
		if heartbeat {
			event.Heartbeat = true
			event.Hardware = "00AF"
			event.Version = "0007"
		}
		result, err := o.Record(ctx, event)
		ok := result != nil && result.Applied
		if result != nil && (result.HeartbeatDevice != nil) != (expected && heartbeat) {
			t.Fatal("乱序事件或状态上报不应刷新心跳窗口")
		}
		if err != nil || ok != expected {
			t.Fatalf("上报偏移 %v，生效 %t，错误 %v", offset, ok, err)
		}
	}
	first := &pb.OpsRunState{EventId: "start1", UsageState: "using"}
	record(0, true, first, true)
	record(0, true, first, false)
	record(30*time.Second, false, &pb.OpsRunState{UsageState: "idle"}, true)
	record(10*time.Second, true, first, true)
	record(5*time.Second, true, first, false)
	mode := int32(0)
	record(30*time.Second+time.Microsecond, false, &pb.OpsRunState{ModeValue: &mode}, true)
	got, err = o.Snapshot(ctx, access, id)
	if err != nil || got.GetLastHeartbeatAtMs() != start.Add(10*time.Second).UnixMilli() || got.GetUsageState() != "idle" || got.ModeValue == nil || got.GetFirmwareVersion() != "0007" || got.GetHardwareCode() != "00AF" {
		t.Fatal("迟到心跳覆盖运行状态或者模式冒充心跳")
	}
	record(40*time.Second, true, nil, true)
	record(6*time.Minute, true, nil, true)
	record(7*time.Minute, false, &pb.OpsRunState{EventId: "second", UsageState: "using"}, true)
	record(8*time.Minute, false, &pb.OpsRunState{EventId: "third", UsageState: "using"}, true)
	record(9*time.Minute, false, &pb.OpsRunState{EventId: "third", UsageState: "using"}, false)
	record(10*time.Minute, false, &pb.OpsRunState{UsageState: "unknown"}, true)
	state, err := o.Usage(ctx, id, 1, 20)
	if err != nil || state.GetTotal() != 3 || state.GetUnresolved() != 2 || state.GetCompletedMs() != 30000 {
		t.Fatalf("完结与未知时段汇总错误 %v", err)
	}
	if ok, err := o.Connectivity(ctx, no, start.Add(7*time.Minute), "offline"); err != nil || !ok {
		t.Fatal("离线区间未记录")
	}
	if ok, err := o.Connectivity(ctx, no, start.Add(6*time.Minute), "online"); err != nil || ok {
		t.Fatal("旧上线事件覆盖离线状态")
	}
	result, err := o.Timeline(ctx, access, id, start.Add(-time.Minute), start.Add(11*time.Minute))
	if err != nil || len(result.GetSamples()) != 2 || result.Samples[1].GetGapMs() != 320000 {
		t.Fatalf("心跳采样未使用实际间隔 %v", err)
	}
	expect := []string{"unknown", "online", "unknown", "online", "offline"}
	if len(result.Periods) != len(expect) {
		t.Fatalf("在线区间数量错误 %d", len(result.Periods))
	}
	for i, p := range result.Periods {
		if p.State != expect[i] || i > 0 && result.Periods[i-1].ToMs != p.FromMs {
			t.Fatal("在线时间线不连续或未知区间被覆盖")
		}
	}
	access.Scopes[0].ReadableFields = nil
	hidden, err := o.Snapshot(ctx, access, id)
	if err != nil || hidden.UsageState != nil || hidden.HardwareCode != nil || hidden.FirmwareVersion != nil || hidden.LastHeartbeatAtMs != nil {
		t.Fatal("未授权的快照字段外泄")
	}
}

// testOpsCleanup 只在开发库没有其他到期记录时，以本事务样本验证回收边界。
func testOpsCleanup(t *testing.T, o Operations, id int64) {
	ctx := t.Context()
	var safe bool
	if err := o.Tx.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT FROM device.heartbeat_sample WHERE expires_at<=statement_timestamp()+interval '1 minute')").Scan(&safe); err != nil {
		t.Fatal("清理前检查失败")
	}
	if !safe {
		t.Log("存在其他到期数据，跳过本轮批量回收验证")
		return
	}
	if _, err := o.Tx.ExecContext(ctx, "UPDATE device.heartbeat_sample SET expires_at=received_at+interval '1 hour' WHERE device_id=$1", id); err != nil {
		t.Fatal("合成样本到期时间设置失败")
	}
	if _, err := o.Tx.ExecContext(ctx, "INSERT INTO device.heartbeat_sample(id,device_id,received_at,expires_at) VALUES($1,$2,now(),now()+interval '1 day')", -idgen.Device(), id); err != nil {
		t.Fatal("未过期样本创建失败")
	}
	for _, want := range []int64{1, 1, 0} {
		if count, err := o.ExpireSamples(ctx, 1); err != nil || count != want {
			t.Fatalf("到期样本清理数量错误，预期 %d，实际 %d", want, count)
		}
	}
}

// testOpsOtaSampling 传输后无版本的心跳不重复采样，传输前和同一时刻的版本不作升级证据。
func testOpsOtaSampling(t *testing.T, o Operations, id int64, no string) {
	ctx := t.Context()
	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	version := rand.Text()
	firmware, task, batch, target := -idgen.Device(), -idgen.Device(), -idgen.Device(), -idgen.Device()
	// 只在本事务中建立合成升级记录，无需真实固件和传输。
	insert := func(query string, args ...any) {
		t.Helper()
		if _, err := o.Tx.ExecContext(ctx, query, args...); err != nil {
			t.Fatal("合成升级记录写入失败")
		}
	}
	insert("INSERT INTO device.device_hardware(id,code,name) VALUES($1,'00AF','采样测试') ON CONFLICT(code) DO NOTHING", -idgen.Device())
	insert(`INSERT INTO device.firmware(id,hardware_id,version,file_id)
	    SELECT $1,id,$2,$3 FROM device.device_hardware WHERE code='00AF'`, firmware, version, -idgen.Device())
	insert(`INSERT INTO device.ota_task(id,firmware_id,target_version,hardware_id,created_by)
	    SELECT $1,id,version,hardware_id,82 FROM device.firmware WHERE id=$2`, task, firmware)
	insert("INSERT INTO device.ota_batch(id,task_id,sequence_no) VALUES($1,$2,1)", batch, task)
	insert(`INSERT INTO device.ota_target(id,task_id,batch_id,device_id,hardware_id,hardware_code,status,progress,transferred_at)
	    SELECT $1,id,$2,$3,hardware_id,'00AF','transferred',100,$4 FROM device.ota_task WHERE id=$5`, target, batch, id, at, task)
	// 校验当前报告与采样是否都遵守升级证据的时间顺序。
	heartbeat := func(offset time.Duration, v string) {
		t.Helper()
		applied, err := o.Record(ctx, OpsEvent{No: no, At: at.Add(offset), Heartbeat: true, Hardware: "00AF", Version: v, SampleInterval: 5 * time.Minute, Retention: 24 * time.Hour})
		if err != nil || !applied.Applied || applied.HeartbeatDevice == nil || *applied.HeartbeatDevice != id {
			t.Fatal("升级采样心跳未生效")
		}
	}
	heartbeat(-time.Second, version)
	heartbeat(0, version)
	heartbeat(time.Second, "")
	heartbeat(2*time.Second, "")
	var empty bool
	if err := o.Tx.QueryRowContext(ctx, "SELECT reported_at IS NULL FROM device.ota_target WHERE id=$1", target).Scan(&empty); err != nil || !empty {
		t.Fatal("传输前或缺少版本的心跳被当成升级证据")
	}
	heartbeat(3*time.Second, "older")
	heartbeat(4*time.Second, "older")
	heartbeat(5*time.Second, version)
	heartbeat(6*time.Second, "older")
	var reported string
	var stamp time.Time
	if err := o.Tx.QueryRowContext(ctx, "SELECT reported_at,reported_version FROM device.ota_target WHERE id=$1", target).Scan(&stamp, &reported); err != nil || reported != version || !stamp.Equal(at.Add(5*time.Second)) {
		t.Fatal("后续版本未被确认或确认后被覆盖")
	}
	var samples int
	if err := o.Tx.QueryRowContext(ctx, "SELECT count(*) FROM device.heartbeat_sample WHERE device_id=$1 AND received_at BETWEEN $2 AND $3", id, at.Add(-time.Second), at.Add(6*time.Second)).Scan(&samples); err != nil || samples != 5 {
		t.Fatalf("关键升级样本数量应为 5，实际 %d", samples)
	}
}

// testOpsCommands 验证禁用和能力校验、流水幂等、实际发送和延迟应答。
func testOpsCommands(t *testing.T, o Operations, id int64, no string) {
	ctx := t.Context()
	req := "req_" + rand.Text()
	if _, err := o.Reserve(ctx, id, 100, req, "start"); !errors.Is(err, ErrOpsConflict) {
		t.Fatalf("未激活设备必须拒绝 %v", err)
	}
	if _, err := o.Tx.ExecContext(ctx, "UPDATE device.device SET status='enabled' WHERE id=$1", id); err != nil {
		t.Fatal("样机启用失败")
	}
	if _, err := o.Reserve(ctx, id, 100, req, "start"); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("未开启能力必须拒绝")
	}
	var feature int64
	err := o.Tx.QueryRowContext(ctx, `WITH inserted AS (INSERT INTO device.device_capability(id,code,name) VALUES($1,'run_control','合成启停能力')
        ON CONFLICT(code) DO NOTHING RETURNING id)
        SELECT id FROM inserted UNION ALL SELECT id FROM device.device_capability WHERE code='run_control' AND enabled LIMIT 1`, -idgen.Device()).Scan(&feature)
	if err != nil {
		t.Fatal("测试能力插入失败")
	}
	if _, err = o.Tx.ExecContext(ctx, `INSERT INTO device.device_capability_override(id,device_id,capability_id,enabled,reason) VALUES($1,$2,$3,true,'合成测试')`, -idgen.Device(), id, feature); err != nil {
		t.Fatal("测试能力配置失败")
	}
	original, err := o.Reserve(ctx, id, 100, req, "start")
	if err != nil || !original.Fresh || original.No != no {
		t.Fatalf("首次请求未锁定 %v", err)
	}
	dup, err := o.Reserve(ctx, id, 100, req, "start")
	if err != nil || dup.Fresh || dup.Command.Id != original.Command.Id {
		t.Fatal("重复请求不得重新发出")
	}
	if _, err = o.Reserve(ctx, id, 100, req, "stop"); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("请求号不可复用于其他动作")
	}
	if _, err = o.Reserve(ctx, id, 101, req, "start"); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("请求号不可复用于其他操作者")
	}
	if _, err = o.Reserve(ctx, id, 100, req+"m", "mode:0"); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("启停能力不可替代模式切换能力")
	}
	now := time.Now().UnixMilli()
	receipt := &pb.OpsReceipt{DeviceNo: no, RequestId: req, SentAtMs: &now, Status: "timeout"}
	early := original.Command.CreatedAtMs - 1
	if _, err = o.Settle(ctx, &pb.OpsReceipt{DeviceNo: no, RequestId: req, SentAtMs: &early, Status: "sent"}); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("发送时间不得早于请求创建")
	}
	if _, err = o.Settle(ctx, receipt); err != nil {
		t.Fatalf("超时确认失败 %v", err)
	}
	page, err := o.Commands(ctx, id, req, 1, 20)
	if err != nil || len(page.GetItems()) != 1 || page.Items[0].AckAtMs != nil || page.Items[0].Status != "timeout" {
		t.Fatal("未应答不得设置应答时间")
	}
	ack := now + 50
	receipt.Status, receipt.AckAtMs = "ack", &ack
	if _, err = o.Settle(ctx, receipt); err != nil {
		t.Fatal("真实延迟应答应保留")
	}
	if applied, err := o.Settle(ctx, receipt); err != nil || applied {
		t.Fatal("重复回执不能重复推进")
	}
	page, err = o.Commands(ctx, id, req, 1, 20)
	if err != nil || page.Items[0].GetAckAtMs() != ack {
		t.Fatal("应答查询失败")
	}
}

// testOpsRepairs 维修必须绑定同一设备和故障，结案后不允许追加。
func testOpsRepairs(t *testing.T, o Operations, id int64) {
	ctx := t.Context()
	file := -idgen.Device()
	_, err := o.Tx.ExecContext(ctx, `INSERT INTO platform.sys_file_category(id,code,name)
        VALUES ($1,'device_fault','故障附件测试') ON CONFLICT(code) DO NOTHING`, -idgen.Device())
	if err != nil {
		t.Fatal("测试图片分类创建失败")
	}
	_, err = o.Tx.ExecContext(ctx, `INSERT INTO platform.sys_file(id,category_id,bucket,object_key,original_name,size_bytes,mime_type,sha256,status,uploaded_by,verified_at)
        SELECT $1,id,'test',$2,'demo.png',30,'image/png',repeat('0',64),'ready',82,statement_timestamp()
        FROM platform.sys_file_category WHERE code='device_fault'`, file, rand.Text())
	if err != nil {
		t.Fatal("故障图片元数据模拟失败")
	}
	if _, err = o.Report(ctx, id, 83, "冒用他人图片", []int64{file}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("不能关联他人上传的私有图片")
	}
	faultID, err := o.Report(ctx, id, 82, "合成问题", []int64{file})
	if err != nil {
		t.Fatal("故障登记失败")
	}
	if allowed, err := o.VerifyImage(ctx, id, file); err != nil || !allowed {
		t.Fatal("已关联的本机图片未放行")
	}
	if allowed, err := o.VerifyImage(ctx, id+1, file); err != nil || allowed {
		t.Fatal("跨设备读取故障图片未拒绝")
	}
	if _, err = o.Fault(ctx, id+1, faultID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("不能跨设备读取故障")
	}
	if err = o.Repair(ctx, id, faultID, 82, "逐项检查", ""); err != nil {
		t.Fatal("维修登记失败")
	}
	if err = o.Repair(ctx, id, faultID, 82, "", "维修完成"); err != nil {
		t.Fatal("维修结案失败")
	}
	if err = o.Repair(ctx, id, faultID, 82, "重复维修", ""); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("结案后不能追加维修")
	}
	detail, err := o.Fault(ctx, id, faultID)
	if err != nil || len(detail.FileIds) != 1 || detail.FileIds[0] != file || len(detail.Repairs) != 2 || detail.Fault.GetResolution() != "维修完成" || detail.Fault.ClosedAtMs == nil {
		t.Fatal("维修过程和关闭时间未保留")
	}
	if list, err := o.Faults(ctx, id, 1, 20); err != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].Status != "closed" {
		t.Fatal("故障分页或最终状态错误")
	}
	if ok, err := o.VerifyImage(ctx, id, 1); err != nil || ok {
		t.Fatal("未关联私有附件被放行")
	}
}
