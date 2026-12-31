//go:build integration

package model

import (
	"context"
	"crypto/rand"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
	"time"
)

// upgradeAuthority 模拟放行后撤权和重新授权，只认可本次批准人。
type upgradeAuthority struct {
	identity.Identity
	authorized int64
}

// CheckUpgradeGrant 让测试直接核对领取时传入的批准人。
func (a *upgradeAuthority) CheckUpgradeGrant(_ context.Context, in *identity.CheckUpgradeGrantRequest, _ ...grpc.CallOption) (*identity.CheckUpgradeGrantReply, error) {
	return &identity.CheckUpgradeGrantReply{Allowed: a.authorized == in.ActorId}, nil
}

// TestLocalOta 在同一事务中核对升级预览、放行、安装保护、证据和复核，退出时整体回滚。
func TestLocalOta(t *testing.T) {
	t.Chdir("../../../..")
	ctx := t.Context()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法连接本地开发库")
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启事务")
	}
	// 失败时同样撤销本次写入。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("事务回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	// 保留第一处失败的位置。
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// 只写入本事务内的独立样本。
	exec := func(sql string, args ...any) { t.Helper(); _, err := tx.ExecContext(ctx, sql, args...); check(err) }
	actor, file, hw := idgen.Device(), idgen.Platform(), idgen.Device()
	a, b, c := -idgen.Device(), idgen.Device(), idgen.Device()
	grant := &upgradeAuthority{}
	s := OtaStore{Tx: tx, Identity: grant}
	acc := &pb.DeviceAccess{ActorId: actor, Scopes: []*pb.GrantDeviceScope{{All: true, ReadableFields: []string{"firmware_version"}}}}
	few := &pb.DeviceAccess{ActorId: actor, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{a}}}}
	exec("INSERT INTO platform.sys_file_category(id,code,name,created_by) VALUES($1,'device_firmware','升级回滚测试',$2) ON CONFLICT(code) DO NOTHING", idgen.Platform(), actor)
	exec(`INSERT INTO platform.sys_file(id,category_id,bucket,object_key,original_name,size_bytes,mime_type,uploaded_by,sha256,status,verified_at)
 SELECT $1,id,'test',$2,'test.bin',100,'application/octet-stream',$3,repeat('a',64),'ready',now() FROM platform.sys_file_category WHERE code='device_firmware'`, file, rand.Text(), actor)
	var code string
	check(tx.QueryRowContext(ctx, `SELECT upper(lpad(to_hex(i),4,'0')) FROM generate_series(0,65535)i WHERE NOT EXISTS
 (SELECT FROM device.device_hardware WHERE code=upper(lpad(to_hex(i),4,'0'))) LIMIT 1`).Scan(&code))
	exec("INSERT INTO device.device_hardware(id,code,name) VALUES($1,$2,'回滚硬件')", hw, code)
	for _, id := range []int64{a, b, c} {
		exec("INSERT INTO device.device(id,device_no,name,status) VALUES($1,$2,'回滚设备','enabled')", id, rand.Text())
		if id != c {
			exec("INSERT INTO device.device_state(id,device_id,hardware_id,reported_hardware_code,firmware_version,last_heartbeat_at) VALUES($1,$2,$3,$4,'0017',now())", idgen.Device(), id, hw, code)
		}
	}
	on := true
	fw, err := s.CreateFirmware(ctx, &pb.OtaNewFirmware{Access: acc, HardwareId: hw, Version: "0019", FileId: file, Enabled: &on})
	check(err)
	list, err := s.ListFirmware(ctx, &pb.OtaPage{Page: 1, PageSize: 20, Keyword: "0019"})
	check(err)
	if list.Total == 0 {
		t.Fatal("版本应保留前导零")
	}
	_, err = s.SetOtaSetting(ctx, &pb.OtaSetPreference{Access: acc, Id: a, Mode: "manual", FirmwareId: &fw.Id})
	check(err)
	pref, err := s.GetOtaSetting(ctx, &pb.OtaDevice{Access: acc, Id: a})
	check(err)
	if pref.GetFirmwareId() != fw.Id {
		t.Fatal("偏好未保存")
	}
	same, err := s.SetOtaSetting(ctx, &pb.OtaSetPreference{Access: acc, Id: a, Mode: "manual", FirmwareId: &fw.Id})
	check(err)
	if len(same.ChangedFields) != 0 {
		t.Fatal("幂等设置不能虚报变更")
	}
	edit, err := s.UpdateFirmware(ctx, &pb.OtaEditFirmware{Access: acc, Id: fw.Id, FileId: file, Enabled: &on, ReleaseNotes: "仅改说明"})
	check(err)
	if len(edit.ChangedFields) != 1 || edit.ChangedFields[0] != "release_notes" {
		t.Fatal("固件只审计真实变化")
	}
	p := &pb.OtaPreview{Access: few, DeviceIds: []int64{a, c, b, a}, FirmwareId: fw.Id, BatchSize: 1}
	if _, err = s.PreviewOta(ctx, p); status.Code(err) != codes.NotFound {
		t.Fatal("未授权目标应拒绝整个清单")
	}
	p.Access = acc
	task, err := s.PreviewOta(ctx, p)
	check(err)
	if len(task.Items) != 3 || task.Items[1].Reason != "no_heartbeat" || task.Items[2].SequenceNo != 2 {
		t.Fatal("去重、排除或批次错误")
	}
	_, err = s.UpdateFirmware(ctx, &pb.OtaEditFirmware{Id: fw.Id, FileId: file + 1, Access: acc, Enabled: &on})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatal("已引用的固件不得替换")
	}
	first := &pb.OtaTargetAction{Access: acc, Id: task.Items[0].GetBatchId()}
	second := &pb.OtaTargetAction{Access: acc, Id: task.Items[2].GetBatchId()}
	if _, err = s.ReleaseOtaBatch(ctx, second); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("不应越批放行")
	}
	_, err = s.ReleaseOtaBatch(ctx, first)
	check(err)
	claim := &pb.OtaClaim{DeviceId: a}
	if _, err = s.ClaimOtaTransfer(ctx, claim); status.Code(err) != codes.PermissionDenied {
		t.Fatal("放行后撤权必须拦截", err)
	}
	grant.authorized = actor
	_, err = s.PauseOtaBatch(ctx, first)
	check(err)
	if _, err = s.ClaimOtaTransfer(ctx, claim); err == nil {
		t.Fatal("暂停时不得领取")
	}
	_, err = s.ReleaseOtaBatch(ctx, first)
	check(err)
	transfer, err := s.ClaimOtaTransfer(ctx, claim)
	check(err)
	if transfer.FileId != file || transfer.Version != "0019" {
		t.Fatal("传输文件错误")
	}
	if _, err = s.ClaimOtaTransfer(ctx, claim); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("不允许重复领取")
	}
	progress := &pb.OtaProgress{TargetId: transfer.TargetId, DeviceId: a, Status: "awaiting_ack", Progress: 94}
	_, err = s.ReportOtaProgress(ctx, progress)
	check(err)
	progress.Progress = 90
	if _, err = s.ReportOtaProgress(ctx, progress); err == nil {
		t.Fatal("进度不能回退")
	}
	progress.Status = "transferred"
	progress.Progress = 100
	t.Setenv("IOT_OTA_PROTECTION_SECONDS", "650")
	_, err = s.ReportOtaProgress(ctx, progress)
	check(err)
	var at time.Time
	check(tx.QueryRowContext(ctx, "SELECT transferred_at FROM device.ota_target WHERE id=$1 AND protected_until=transferred_at+interval '650 seconds'", transfer.TargetId).Scan(&at))
	if _, err = s.ClaimOtaTransfer(ctx, claim); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("安装保护期内禁止执行")
	}
	query := &pb.OtaTaskQuery{Access: few, Id: task.Id}
	// 证据判定与可见范围分开校验。
	evidence := func(want string) {
		t.Helper()
		view, err := s.GetOtaTask(ctx, query)
		check(err)
		if len(view.Items) != 1 || view.Items[0].Confirmation != want || view.Items[0].ReportedVersion != nil || view.Items[0].OriginalVersion != nil {
			t.Fatalf("证据或版本隔离错误，预期 %s", want)
		}
	}
	check(ObserveOtaHeartbeat(ctx, tx, a, at, "0019"))
	evidence("pending")
	check(ObserveOtaHeartbeat(ctx, tx, a, at.Add(2*time.Second), "0017"))
	evidence("mismatch")
	check(ObserveOtaHeartbeat(ctx, tx, a, at.Add(time.Second), "0019"))
	evidence("mismatch")
	check(ObserveOtaHeartbeat(ctx, tx, a, at.Add(3*time.Second), "0019"))
	evidence("confirmed")
	check(ObserveOtaHeartbeat(ctx, tx, a, at.Add(4*time.Second), "0017"))
	evidence("confirmed")
	_, err = s.ReleaseOtaBatch(ctx, second)
	check(err)
	transfer, err = s.ClaimOtaTransfer(ctx, &pb.OtaClaim{DeviceId: b})
	check(err)
	_, err = s.ReportOtaProgress(ctx, &pb.OtaProgress{DeviceId: b, TargetId: transfer.TargetId, Status: "failed", Reason: "timeout"})
	check(err)
	tasks, err := s.ListOtaTasks(ctx, &pb.OtaPage{Page: 1, PageSize: 20, Access: acc})
	check(err)
	if len(tasks.Items) == 0 || tasks.Items[0].PendingReview != 1 || tasks.Items[0].Status != "closed" {
		t.Fatal("任务待办未生成")
	}
	_, err = s.ReviewOtaTarget(ctx, &pb.OtaTargetAction{Access: acc, Id: transfer.TargetId})
	check(err)
	query.Access = acc
	query.PendingOnly = true
	view, err := s.GetOtaTask(ctx, query)
	check(err)
	if len(view.Items) != 0 {
		t.Fatal("复核后仍在待办")
	}
	query.PendingOnly = false
	view, err = s.GetOtaTask(ctx, query)
	check(err)
	if view.Items[2].Status != "failed" || view.Items[2].ReviewedAt == nil || view.Items[0].GetReportedVersion() != "0019" {
		t.Fatal("复核移除了证据")
	}
	// 批次放行后设备上报硬件变化，禁止按旧的预览结果传输。
	p.DeviceIds = []int64{b}
	another, err := s.PreviewOta(ctx, p)
	check(err)
	action := &pb.OtaTargetAction{Id: another.Items[0].GetBatchId(), Access: few}
	if _, err = s.ReleaseOtaBatch(ctx, action); err == nil {
		t.Fatal("越权放行")
	}
	action.Access = acc
	_, err = s.ReleaseOtaBatch(ctx, action)
	check(err)
	exec("UPDATE device.device_state SET hardware_id=NULL,reported_hardware_code=NULL WHERE device_id=$1", b)
	blocked, err := s.ClaimOtaTransfer(ctx, &pb.OtaClaim{DeviceId: b})
	check(err)
	if blocked.TargetId != 0 || blocked.FileId != 0 {
		t.Fatal("硬件变化后仍然允许传输")
	}
	changed, err := s.GetOtaTask(ctx, &pb.OtaTaskQuery{Id: another.Id, Access: acc})
	check(err)
	if changed.Items[0].Reason != "hardware_mismatch" || changed.Items[0].Status != "failed" {
		t.Fatal("缺少硬件变化依据")
	}
}
