//go:build integration

package model

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalFleet 在独立事务内覆盖档案、扫码、导入、分组、能力及生命周期的连续业务行为。
func TestLocalFleet(t *testing.T) {
	t.Chdir("../../../..")
	ctx := t.Context()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("本地配置不可用")
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("事务不可用")
	}
	// 即使断言中断也不保留任何测试样本。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("档案样本回滚失败")
		}
	}()
	var name string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&name) != nil || name != "iot_szld_v2" {
		t.Fatal("非开发库")
	}
	f := Fleet{Tx: tx}
	key := rand.Text()
	code, sn, title := "001"+key, "0000"+key, "合成设备"+key
	fields := []string{"device_no", "sn", "name", "model_id", "status"}
	a := &pb.DeviceAccess{ActorId: idgen.Device(), Scopes: []*pb.GrantDeviceScope{{All: true, ReadableFields: fields, WritableFields: fields}}}
	c := Catalog{DB: tx}
	product, model, other := -idgen.Device(), -idgen.Device(), -idgen.Device()
	if c.Create(ctx, ProductKind, CatalogItem{ID: product, Code: key, Name: "系列", Enabled: true}) != nil {
		t.Fatal("系列创建失败")
	}
	for n, id := range []int64{model, other} {
		if c.Create(ctx, ModelKind, CatalogItem{ID: id, ProductID: &product, Code: []string{"A", "B"}[n] + key, Name: "型号", Enabled: true}) != nil {
			t.Fatal("型号创建失败")
		}
	}
	values := &pb.FleetFields{DeviceNo: &code, Sn: &sn, Name: &title, ModelId: &model}
	created, err := f.CreateFleetDevice(ctx, &pb.FleetCreateRequest{Access: a, Fields: values})
	if err != nil || created.GetId() <= 0 {
		t.Fatal("档案创建失败", status.Code(err))
	}
	id := created.Id
	target := &pb.FleetTargetRequest{Access: a, Id: &id}
	restricted := &pb.DeviceAccess{ActorId: a.ActorId, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{id}, ReadableFields: []string{"sn"}, WritableFields: []string{"name"}}, {All: true, WritableFields: []string{"device_no"}}}}
	hidden := &pb.DeviceAccess{ActorId: a.ActorId}
	if _, err = f.ImportFleetDevices(ctx, &pb.FleetImportRequest{Access: hidden, Rows: []*pb.FleetFields{values}}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("导入整个请求缺少全设备角色却未被拒绝")
	}
	if _, err = f.CreateFleetDevice(ctx, &pb.FleetCreateRequest{Access: restricted, Fields: values}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("局部字段权限被用于建档")
	}
	if _, err := f.GetFleetDevice(ctx, &pb.FleetTargetRequest{Access: hidden, Id: &id}); status.Code(err) != codes.NotFound {
		t.Fatal("越权读取设备")
	}
	if _, err := f.UpdateFleetDevice(ctx, &pb.FleetUpdateRequest{Access: restricted, Id: &id, Fields: &pb.FleetFields{Name: &title, DeviceNo: &code}}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("写权限被跨角色拼接")
	}
	qr, err := f.GetFleetCode(ctx, &pb.FleetCodeRequest{Access: a, Id: &id, Field: "sn"})
	if err != nil || !strings.Contains(qr.Payload, sn) {
		t.Fatal("二维码文本未保留前导零")
	}
	raw, err := base64.StdEncoding.DecodeString(qr.PngBase64)
	if err != nil {
		t.Fatal("二维码内容无效")
	}
	if _, err := png.Decode(bytes.NewReader(raw)); err != nil {
		t.Fatal("二维码不是有效 PNG")
	}
	found, err := f.ScanFleetCode(ctx, &pb.FleetScanRequest{Access: a, Payload: qr.Payload})
	if err != nil || found.GetId() != id || found.GetSn() != sn {
		t.Fatal("扫码未回查原档案")
	}
	if _, err := f.ScanFleetCode(ctx, &pb.FleetScanRequest{Access: hidden, Payload: code}); status.Code(err) != codes.NotFound {
		t.Fatal("无权标识被命中")
	}
	checkFleetFilter(t, f, a, id, key)
	checkFleetCapabilities(t, f, a, id, other, key)
	checkFleetHistory(t, f, a, id, key)
	alt, newSN, dupNo, dupSN := "A"+code, "B"+sn, strings.ToLower(code), strings.ToLower(sn)
	batch, err := f.ImportFleetDevices(ctx, &pb.FleetImportRequest{Access: a, Rows: []*pb.FleetFields{
		{DeviceNo: &dupNo, Sn: &newSN, Name: &title}, {DeviceNo: &alt, Sn: &dupSN, Name: &title},
		{DeviceNo: &alt, Sn: &newSN, Name: &title}, {DeviceNo: &alt, Name: &title}, {Name: &title},
	}})
	if err != nil || len(batch.Rows) != 5 || batch.Rows[0].Error == nil || batch.Rows[1].Error == nil || batch.Rows[2].GetId() == 0 || batch.Rows[3].Error == nil || batch.Rows[4].Error == nil {
		t.Fatal("逐行导入结果错误", status.Code(err))
	}
	var count int
	if tx.QueryRowContext(ctx, "SELECT count(*) FROM device.device_lifecycle_log WHERE device_id=$1 AND from_status IS NULL", batch.Rows[2].GetId()).Scan(&count) != nil || count != 1 {
		t.Fatal("导入成功行未生成唯一建档事件")
	}
	if _, err := f.UpdateFleetDevice(ctx, &pb.FleetUpdateRequest{Access: a, Id: &id, Fields: &pb.FleetFields{Sn: &newSN}}); status.Code(err) != codes.AlreadyExists {
		t.Fatal("编辑写入了重复 SN")
	}
	if _, err := f.UpdateFleetDevice(ctx, &pb.FleetUpdateRequest{Access: a, Id: &id, Fields: &pb.FleetFields{DeviceNo: &alt}}); status.Code(err) != codes.AlreadyExists {
		t.Fatal("编辑写入了重复设备编号")
	}
	if _, err := c.SetEnabled(ctx, ModelKind, model, false); err != nil {
		t.Fatal("停用型号失败")
	}
	if _, err := f.PreviewFleetModel(ctx, &pb.FleetPreviewRequest{Access: a, Id: &id, ModelId: &model}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("档案换绑停用型号未被拒绝")
	}
	if _, err := c.SetEnabled(ctx, ProductKind, product, false); err != nil {
		t.Fatal("停用产品失败")
	}
	n := "NEW" + key
	if _, err := f.CreateFleetDevice(ctx, &pb.FleetCreateRequest{Access: a, Fields: &pb.FleetFields{DeviceNo: &n, Name: &title, ModelId: &other}}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("停用产品下仍可新增绑定")
	}
	if item, err := f.GetFleetDevice(ctx, target); err != nil || item.GetModelId() != other {
		t.Fatal("产品停用破坏历史档案")
	}
	if saved, err := f.UpdateFleetDevice(ctx, &pb.FleetUpdateRequest{Access: a, Id: &id, Fields: &pb.FleetFields{ModelId: &other, Sn: &sn}}); err != nil || len(saved.ChangedFields) != 0 {
		t.Fatal("保留已停用归属不应产生变更")
	}
	remove, err := f.PreviewFleetModel(ctx, &pb.FleetPreviewRequest{Access: a, Id: &id})
	if err != nil {
		t.Fatal("预览解除型号失败")
	}
	blank := ""
	patch := &pb.FleetUpdateRequest{Access: a, Id: &id, Fields: &pb.FleetFields{ClearModel: true, Sn: &blank}}
	if _, err = f.UpdateFleetDevice(ctx, patch); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("没有确认就解除了型号")
	}
	patch.Confirmation = &remove.Confirmation
	if saved, err := f.UpdateFleetDevice(ctx, patch); err != nil || len(saved.ChangedFields) != 2 {
		t.Fatal("确认后解除型号和清空 SN 失败")
	}
	if item, err := f.GetFleetDevice(ctx, target); err != nil || item.ModelId != nil || item.Sn != nil || item.GetDeviceNo() != code {
		t.Fatal("清空可选项时其它字段发生变化")
	}
	if _, err = f.GetFleetCode(ctx, &pb.FleetCodeRequest{Access: a, Id: &id, Field: "sn"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("无 SN 设备生成了 SN 二维码")
	}

}

// checkFleetFilter 验证父组防环、多组分页去重与导出的逐台字段权限。
func checkFleetFilter(t *testing.T, f Fleet, a *pb.DeviceAccess, id int64, key string) {
	t.Helper()
	ctx := t.Context()
	enabled := true
	root, err := f.CreateFleetGroup(ctx, &pb.FleetGroupCreateRequest{Access: a, Code: "G" + key, Name: "根", Enabled: &enabled})
	if err != nil {
		t.Fatal("根组创建失败")
	}
	sub, err := f.CreateFleetGroup(ctx, &pb.FleetGroupCreateRequest{Access: a, Code: "H" + key, Name: "子组", Enabled: &enabled, ParentId: &root.Id})
	if err != nil {
		t.Fatal("子组创建失败")
	}
	if _, err := f.UpdateFleetGroup(ctx, &pb.FleetGroupUpdateRequest{Access: a, Id: &root.Id, ParentId: &sub.Id, Name: "环", Enabled: &enabled}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("多级循环未被阻止")
	}
	if _, err := f.SetFleetGroups(ctx, &pb.FleetMembersRequest{Access: a, Id: &id, GroupIds: []int64{root.Id, sub.Id, root.Id}}); err != nil {
		t.Fatal("替换分组失败")
	}
	search := &pb.FleetSearchRequest{Access: a, GroupIds: []int64{root.Id, sub.Id}, Keyword: &key, IncludeChildren: &enabled}
	page, err := f.SearchFleetDevices(ctx, search)
	if err != nil || page.GetTotal() != 1 || len(page.Items) != 1 || page.Items[0].Id != id {
		t.Fatal("多组过滤未去重")
	}
	second := int32(2)
	search.Page = &second
	if page, err = f.SearchFleetDevices(ctx, search); err != nil || page.GetTotal() != 1 || len(page.Items) != 0 {
		t.Fatal("超出末页丢失总数")
	}
	search.Page = nil
	search.Access = &pb.DeviceAccess{ActorId: a.ActorId, Scopes: []*pb.GrantDeviceScope{{DeviceIds: []int64{id}, ReadableFields: []string{"sn"}}}}
	filter := "001" + key
	search.Keyword = &filter
	if page, err = f.SearchFleetDevices(ctx, search); err != nil || page.GetTotal() != 0 {
		t.Fatal("不可读编号影响计数")
	}
	search.Keyword = &key
	csv, err := f.ExportFleetDevices(ctx, search)
	if err != nil || !strings.Contains(csv.GetCsv(), "0000"+key) || strings.Contains(csv.GetCsv(), "001"+key) || strings.Contains(csv.GetCsv(), "合成设备") {
		t.Fatal("导出与查询字段权限不一致")
	}
	if _, err = f.GetFleetCode(ctx, &pb.FleetCodeRequest{Access: search.Access, Id: &id, Field: "device_no"}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("二维码导出未经授权的设备编号")
	}
	if _, err = f.SetFleetGroups(ctx, &pb.FleetMembersRequest{Access: a, Id: &id, GroupIds: []int64{sub.Id}}); err != nil {
		t.Fatal("移出父组失败")
	}
	search.GroupIds = []int64{root.Id}
	search.IncludeChildren = nil
	if page, err = f.SearchFleetDevices(ctx, search); err != nil || page.Total != 0 {
		t.Fatal("未指定递归时命中了子组")
	}
	search.IncludeChildren = &enabled
	if page, err = f.SearchFleetDevices(ctx, search); err != nil || page.Total != 1 {
		t.Fatal("递归未命中子组")
	}
	off := false
	if _, err = f.UpdateFleetGroup(ctx, &pb.FleetGroupUpdateRequest{Access: a, Id: &root.Id, Name: "根", Enabled: &off}); err != nil {
		t.Fatal("停用根组失败")
	}
	target := &pb.FleetTargetRequest{Access: a, Id: &id}
	if gs, err := f.GetFleetGroups(ctx, target); err != nil || len(gs.Items) != 1 || gs.Items[0].Id != sub.Id {
		t.Fatal("停用上级不应清除已有关系")
	}
	if _, err = f.SetFleetGroups(ctx, &pb.FleetMembersRequest{Access: a, Id: &id}); err != nil {
		t.Fatal("清空关系失败")
	}
	if _, err = f.SetFleetGroups(ctx, &pb.FleetMembersRequest{Access: a, Id: &id, GroupIds: []int64{sub.Id}}); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("已停用的上级下可新增成员")
	}
	if gs, err := f.GetFleetGroups(ctx, target); err != nil || len(gs.Items) != 0 {
		t.Fatal("清空分组后仍有残留")
	}

}

// checkFleetCapabilities 核对预览时效、例外优先、总开关否决和恢复默认。
func checkFleetCapabilities(t *testing.T, f Fleet, a *pb.DeviceAccess, id, other int64, key string) {
	t.Helper()
	ctx := t.Context()
	on, off := true, false
	cap, err := f.CreateFleetCapability(ctx, &pb.FleetCapabilityCreateRequest{Access: a, Code: key, Name: "测试能力", Enabled: &on})
	if err != nil {
		t.Fatal("能力创建失败")
	}
	pre := &pb.FleetPreviewRequest{Access: a, Id: &id, ModelId: &other}
	before, err := f.PreviewFleetModel(ctx, pre)
	if err != nil {
		t.Fatal("型号预览失败")
	}
	impact, err := f.PreviewFleetDefault(ctx, &pb.FleetDefaultRequest{Access: a, Id: &other, CapabilityId: &cap.Id, Enabled: &on})
	if err != nil || impact.Affected != 0 {
		t.Fatal("受影响统计错误")
	}
	if _, err = f.SetFleetDefault(ctx, &pb.FleetConfirmDefaultRequest{Access: a, Id: &other, CapabilityId: &cap.Id, Enabled: &on, Confirmation: impact.Confirmation}); err != nil {
		t.Fatal("默认值更新失败")
	}
	edit := &pb.FleetUpdateRequest{Access: a, Id: &id, Fields: &pb.FleetFields{ModelId: &other}, Confirmation: &before.Confirmation}
	if _, err = f.UpdateFleetDevice(ctx, edit); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("失效预览未被阻止")
	}
	after, err := f.PreviewFleetModel(ctx, pre)
	if err != nil {
		t.Fatal("更新预览失败")
	}
	edit.Confirmation = &after.Confirmation
	if _, err = f.UpdateFleetDevice(ctx, edit); err != nil {
		t.Fatal("换型号失败")
	}
	// 只核对合成能力，避免依赖开发库现有能力项。
	check := func(expected bool) {
		t.Helper()
		result, err := f.GetFleetCapabilities(ctx, &pb.FleetTargetRequest{Access: a, Id: &id})
		if err != nil {
			t.Fatal("查询最终能力失败")
		}
		for _, entry := range result.Items {
			if entry.Id == cap.Id && entry.Effective == expected {
				return
			}
		}
		t.Fatal("最终能力错误")
	}
	check(true)
	req := &pb.FleetOverrideRequest{Access: a, Id: &id, CapabilityId: &cap.Id, Enabled: &off, Reason: "测试依据"}
	if _, err = f.SetFleetOverride(ctx, req); err != nil {
		t.Fatal("设置例外失败")
	}
	check(false)
	if _, err = f.RemoveFleetOverride(ctx, &pb.FleetResetRequest{Access: a, Id: &id, CapabilityId: &cap.Id}); err != nil {
		t.Fatal("恢复默认失败")
	}
	check(true)
	impact, err = f.PreviewFleetDefault(ctx, &pb.FleetDefaultRequest{Access: a, Id: &other, CapabilityId: &cap.Id, Enabled: &off})
	if err != nil || impact.Affected != 1 {
		t.Fatal("关闭型号默认能力未计入受影响设备")
	}
	req.Enabled = &on
	req.Reason = " "
	if _, err = f.SetFleetOverride(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatal("单机例外未强制填写依据")
	}
	req.Reason = "获准开启单机能力"
	if _, err = f.SetFleetOverride(ctx, req); err != nil {
		t.Fatal("开启单机能力失败")
	}
	change := &pb.FleetConfirmDefaultRequest{Access: a, Id: &other, CapabilityId: &cap.Id, Enabled: &off, Confirmation: impact.Confirmation}
	if _, err = f.SetFleetDefault(ctx, change); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("设备已有覆盖后仍能使用旧的影响预览")
	}
	impact, err = f.PreviewFleetDefault(ctx, &pb.FleetDefaultRequest{Access: a, Id: &other, CapabilityId: &cap.Id, Enabled: &off})
	if err != nil || impact.Affected != 0 {
		t.Fatal("影响范围包含覆盖设备")
	}
	change.Confirmation = impact.Confirmation
	if _, err = f.SetFleetDefault(ctx, change); err != nil {
		t.Fatal("关闭默认能力失败")
	}
	check(true)
	if _, err = f.RemoveFleetOverride(ctx, &pb.FleetResetRequest{Access: a, Id: &id, CapabilityId: &cap.Id}); err != nil {
		t.Fatal("恢复当前默认失败")
	}
	check(false)
	if _, err = f.SetFleetOverride(ctx, req); err != nil {
		t.Fatal("型号默认关闭时不允许按授权打开例外")
	}
	check(true)
	if _, err = f.UpdateFleetCapability(ctx, &pb.FleetCapabilityUpdateRequest{Access: a, Id: &cap.Id, Name: "测试能力", Enabled: &off}); err != nil {
		t.Fatal("能力总开关失败")
	}
	check(false)
	if _, err = f.SetFleetOverride(ctx, req); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("总开关关闭后仍然允许设备例外开启")
	}
}

// checkFleetHistory 校验首次激活、禁用、恢复及重复事件不重复记账。
func checkFleetHistory(t *testing.T, f Fleet, a *pb.DeviceAccess, id int64, key string) {
	t.Helper()
	ctx := t.Context()
	on, off := true, false
	req := &pb.FleetStatusRequest{Access: a, Id: &id, Enabled: &on, EventId: "E" + key, Reason: "恢复测试"}
	if _, err := f.SetFleetStatus(ctx, req); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("未激活设备不能直接恢复")
	}
	event := &pb.FleetActivateRequest{Access: a, Id: &id, EventId: key, Reason: "激活测试"}
	for range 2 {
		if _, err := f.ActivateFleetDevice(ctx, event); err != nil {
			t.Fatal("重复激活事件处理失败")
		}
	}
	event.Reason = "相同事件号改写理由"
	if _, err := f.ActivateFleetDevice(ctx, event); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("相同事件号不同意图被接受")
	}
	if _, err := f.SetFleetStatus(ctx, &pb.FleetStatusRequest{Access: a, Id: &id, Enabled: &off, EventId: "D" + key, Reason: "停用测试"}); err != nil {
		t.Fatal("停用失败")
	}
	if _, err := f.SetFleetStatus(ctx, req); err != nil {
		t.Fatal("恢复失败")
	}
	events, err := f.GetFleetHistory(ctx, &pb.FleetHistoryRequest{Access: a, Id: &id, Page: 1, PageSize: 10})
	if err != nil || events.GetTotal() != 4 || len(events.Items) != 4 || events.Items[0].ToStatus != "enabled" || events.Items[0].GetOperatorId() != a.ActorId {
		t.Fatal("生命周期有重复记录或缺少操作人")
	}
}
