//go:build integration

package logic

import (
	"crypto/rand"
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// TestLocalSettings 在开发库回滚事务内使用真实 RPC 逻辑、固定类型字段和 V2 约束。
func TestLocalSettings(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("打开开发库失败")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("事务不可用")
	}
	// 即使用例提前结束也不保留合成记录。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("平台测试事务回滚失败")
		}
	}()
	var target string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&target) != nil || target != "iot_szld_v2" {
		t.Fatal("目标库不符")
	}
	sc := &svc.ServiceContext{DB: tx}
	// 写入或不变量不符时只报告测试位置。
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// 约束失败由保存点恢复，保证后续用例在同一事务中执行。
	reject := func(want codes.Code, run func() error) {
		t.Helper()
		_, err := tx.ExecContext(ctx, "SAVEPOINT reject_setting")
		check(err)
		err = run()
		if status.Code(err) != want || strings.Contains(err.Error(), "SENSITIVE") {
			t.Fatalf("错误分类不符，实际 %s，预期 %s", status.Code(err), want)
		}
		_, err = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT reject_setting")
		check(err)
		_, err = tx.ExecContext(ctx, "RELEASE SAVEPOINT reject_setting")
		check(err)
	}
	code := "test_" + strings.ToLower(rand.Text())
	yes, no, ord := proto.Bool(true), proto.Bool(false), proto.Int32(0)
	makeType := NewCreateDictTypeLogic(ctx, sc).CreateDictType
	typ := &pb.NewDictType{ActorId: 8, Code: code, Name: "状态", Enabled: yes, SortOrder: ord}
	dt, err := makeType(typ)
	check(err)
	// 同一编码只能创建一次。
	reject(codes.AlreadyExists, func() error { _, err := makeType(typ); return err })
	makeItem := NewCreateDictItemLogic(ctx, sc).CreateDictItem
	item := &pb.NewDictItem{ActorId: 8, TypeId: &dt.Id, Label: "正常", Value: "OK", Color: "#0044ff", Icon: "circle-check", Enabled: yes, SortOrder: ord}
	first, err := makeItem(item)
	check(err)
	// 同类相同稳定值必须冲突。
	reject(codes.AlreadyExists, func() error { _, err := makeItem(item); return err })
	typ.Code = code + "_other"
	other, err := makeType(typ)
	check(err)
	item.TypeId = &other.Id
	_, err = makeItem(item)
	check(err)
	item.TypeId = &dt.Id
	item.Icon = "https://invalid.test/img"
	// 内置图标名不允许 URL。
	reject(codes.InvalidArgument, func() error { _, err := makeItem(item); return err })
	item.Icon = "circle-check"
	list := NewListDictOptionsLogic(ctx, sc).ListDictOptions
	q := &pb.DictionaryOptionsQuery{ActorId: 8, Code: code, Page: 1, PageSize: 20}
	options, err := list(q)
	check(err)
	if options.Total != 1 || len(options.Items) != 1 || options.Items[0].Id != first.Id {
		t.Fatal("字典类型隔离失败")
	}
	update := NewUpdateDictItemLogic(ctx, sc).UpdateDictItem
	edit := &pb.EditDictItem{ActorId: 8, Id: &first.Id, Label: "历史", Color: "#0044ff", Icon: "circle-check", SortOrder: ord, Enabled: no}
	saved, err := update(edit)
	check(err)
	if !slices.Contains(saved.ChangedFields, "enabled") || !slices.Contains(saved.ChangedFields, "label") {
		t.Fatal("实际变更字段错误")
	}
	saved, err = update(edit)
	check(err)
	if len(saved.ChangedFields) != 0 {
		t.Fatal("重复更新不应审计为变更")
	}
	options, err = list(q)
	check(err)
	if options.Total != 0 {
		t.Fatal("已停用条目仍可选择")
	}
	edit.Enabled = yes
	_, err = update(edit)
	check(err)
	_, err = NewUpdateDictTypeLogic(ctx, sc).UpdateDictType(&pb.EditDictType{ActorId: 8, Id: &dt.Id, Name: "状态", Enabled: no, SortOrder: ord})
	check(err)
	options, err = list(q)
	check(err)
	if options.Total != 0 {
		t.Fatal("停用类型下的条目仍可选择")
	}
	hist, err := NewResolveDictHistoryLogic(ctx, sc).ResolveDictHistory(&pb.DictionaryHistoryQuery{ActorId: 8, Code: code, Value: "OK"})
	check(err)
	if hist.Id != first.Id || hist.TypeEnabled || !hist.Enabled || hist.Label != "历史" {
		t.Fatal("历史显示未保留")
	}
	item.Value = "NEW"
	// 类型停用后不可新增条目。
	reject(codes.FailedPrecondition, func() error { _, err := makeItem(item); return err })
	items, err := NewListDictItemsLogic(ctx, sc).ListDictItems(&pb.DictionaryItemPage{ActorId: 8, Page: 2, PageSize: 1, TypeId: &dt.Id})
	check(err)
	if items.Total != 1 || len(items.Items) != 0 {
		t.Fatal("超过末页时总数不正确")
	}
	var used bool
	check(tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM platform.sys_config WHERE config_key IN ('display.size','display.theme','display.compact'))").Scan(&used))
	if used {
		t.Skip("不改动已有参数，完整参数验证使用空白开发库")
	}
	makeGroup := NewCreateConfigGroupLogic(ctx, sc).CreateConfigGroup
	group := &pb.NewConfigGroup{ActorId: 8, Code: code, Name: "展示", Enabled: yes, SortOrder: ord}
	g1, err := makeGroup(group)
	check(err)
	group.Code = code + "_next"
	g2, err := makeGroup(group)
	check(err)
	create := NewCreateParameterLogic(ctx, sc).CreateParameter
	param := &pb.NewParameter{ActorId: 8, GroupId: &g1.Id, ConfigKey: "display.size", Name: "每页条数", Enabled: yes, NumberValue: proto.Int32(25)}
	size, err := create(param)
	check(err)
	param.GroupId = &g2.Id
	// 参数键在所有组中唯一。
	reject(codes.AlreadyExists, func() error { _, err := create(param); return err })
	for _, arg := range []*pb.NewParameter{
		{ConfigKey: "display.size", StringValue: proto.String("25")},
		{ConfigKey: "display.size", NumberValue: proto.Int32(0)},
		{ConfigKey: "display.size", NumberValue: proto.Int32(101)},
		{ConfigKey: "display.theme", StringValue: proto.String("SENSITIVE")},
		{ConfigKey: "display.theme", StringValue: proto.String("dark"), BooleanValue: no},
		{ConfigKey: "vendor.token", StringValue: proto.String("SENSITIVE")},
		{ConfigKey: "display.compact", BooleanValue: no, Description: "password=SENSITIVE"},
	} {
		arg.ActorId, arg.GroupId, arg.Name, arg.Enabled = 8, &g1.Id, "非法配置", yes
		// 校验失败发生在唯一性检查以前。
		reject(codes.InvalidArgument, func() error { _, err := create(arg); return err })
	}
	config := NewGetEffectiveParameterLogic(ctx, sc).GetEffectiveParameter
	lookup := &pb.ParameterLookup{ActorId: 8, ConfigKey: "display.size"}
	changed, err := NewUpdateParameterLogic(ctx, sc).UpdateParameter(&pb.EditParameter{ActorId: 8, Id: &size.Id, GroupId: &g2.Id, Name: param.Name, Enabled: yes, NumberValue: proto.Int32(26)})
	check(err)
	if !slices.Equal(changed.ChangedFields, []string{"group_id", "config_value"}) {
		t.Fatal("移动分组的变更字段错误")
	}
	current, err := config(lookup)
	check(err)
	if current.GroupId != g2.Id || current.Id != size.Id || current.GetNumberValue() != 26 || current.ValueType != "number" {
		t.Fatal("按键读取错误")
	}
	param.ConfigKey, param.Name, param.NumberValue, param.BooleanValue = "display.compact", "紧凑", nil, no
	_, err = create(param)
	check(err)
	lookup.ConfigKey = param.ConfigKey
	current, err = config(lookup)
	check(err)
	if current.BooleanValue == nil || *current.BooleanValue {
		t.Fatal("布尔假值丢失")
	}
	param.ConfigKey, param.Name, param.BooleanValue, param.StringValue = "display.theme", "主题", nil, proto.String("dark")
	_, err = create(param)
	check(err)
	params, err := NewListParametersLogic(ctx, sc).ListParameters(&pb.ParameterPage{ActorId: 8, GroupId: &g2.Id, Page: 1, PageSize: 20})
	check(err)
	if params.Total != 3 || len(params.Items) != 3 {
		t.Fatal("参数分组统计不符")
	}
	_, err = NewUpdateConfigGroupLogic(ctx, sc).UpdateConfigGroup(&pb.EditConfigGroup{ActorId: 8, Id: &g2.Id, Name: "展示", Enabled: no, SortOrder: ord})
	check(err)
	// 组停用后参数不再作为生效值返回。
	reject(codes.NotFound, func() error { _, err := config(lookup); return err })
}
