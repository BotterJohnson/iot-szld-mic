//go:build integration

package model

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalRhythmDrafts 在本地 V2 回滚事务中核对草稿隔离、分段、适配与发布后的修订保护。
func TestLocalRhythmDrafts(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("本地配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开始事务")
	}
	// 不论断言结果如何都要清除本次样本。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("未完成回滚")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非预期数据库")
	}
	// 失败时只定位调用行，不输出原始数据库错误或测试值。
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal("测试事务未完成", status.Code(err))
		}
	}
	// 模拟外部引用，覆盖被停用的媒体和未知设备型号。
	validate := func(_ context.Context, models []int64, caps []string, files []string) error {
		if slices.Contains(models, 999) || slices.Contains(files, "404") {
			return status.Error(codes.FailedPrecondition, "引用不可用")
		}
		return nil
	}
	d := Drafts{Tx: tx, Validate: validate}
	version := fmt.Sprint(idgen.Rhythm())
	// 无来源时新建，带来源时复制整个版本。
	create := func(suffix string, source *int64) int64 {
		t.Helper()
		v, err := d.CreateRhythmDraft(ctx, &pb.RhythmDraftCreate{Version: version + "." + suffix, Name: "回滚版本", SourceId: source})
		check(err)
		return v.Id
	}
	// 同一事务回查版本的各层真实关联。
	detail := func(id int64) *pb.RhythmVersionDetail {
		t.Helper()
		v, err := LoadRhythmDetail(ctx, tx, id)
		check(err)
		return v
	}
	id := create("0", nil)
	_, err = d.UpdateRhythmDraft(ctx, &pb.RhythmDraftUpdate{Id: &id, Name: "草稿", Version: version + ".01"})
	check(err)
	page, err := d.ListRhythmVersions(ctx, &pb.RhythmVersionQuery{Page: 2, PageSize: 1, Keyword: version})
	check(err)
	if page.Total != 1 || len(page.Items) != 0 {
		t.Fatal("空页总数不符")
	}
	cmd := &pb.RhythmCategoryCreate{Id: &id, Code: rand.Text(), Name: "分类", Icon: "404"}
	if _, err = d.CreateRhythmCategory(ctx, cmd); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("停用媒体不可新增")
	}
	cmd.Icon = "71"
	cat, err := d.CreateRhythmCategory(ctx, cmd)
	check(err)
	mode, err := d.SaveRhythmMode(ctx, &pb.RhythmModeInput{Id: &id, CategoryId: &cat.Id, Code: "test", Name: "模式", Background: "72"})
	check(err)
	edit := &pb.RhythmModeInput{Id: &id, CategoryId: &cat.Id, ModeId: &mode.Id, Code: "test", Name: "新模式", Background: "72"}
	_, err = d.SaveRhythmMode(ctx, edit)
	check(err)
	unchanged, err := d.SaveRhythmMode(ctx, edit)
	check(err)
	if len(unchanged.ChangedFields) != 0 || detail(id).Categories[0].Modes[0].Name != "新模式" {
		t.Fatal("重复更新不能重复记录模式变更")
	}
	fit := &pb.RhythmFitInput{Id: &id, ModeId: &mode.Id, ModelIds: []int64{0, -7}, Capabilities: []string{"run_control", "dynamic_frequency"}}
	_, err = d.SetRhythmFit(ctx, fit)
	check(err)
	fit.ModelIds = []int64{-7, 0}
	unchanged, err = d.SetRhythmFit(ctx, fit)
	check(err)
	if len(unchanged.ChangedFields) != 0 {
		t.Fatal("型号顺序变化不应重建关联")
	}
	fit.ModelIds = []int64{999}
	if _, err = d.SetRhythmFit(ctx, fit); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("无效型号不能替换原关联")
	}
	fitPreview, err := d.PreviewRhythmFit(ctx, &pb.RhythmFitPreview{Id: &id, ModeId: &mode.Id, Capabilities: []string{"run_control"}})
	check(err)
	if fitPreview.Matched || fitPreview.ModelMatched || !slices.Equal(fitPreview.MissingCapabilities, []string{"dynamic_frequency"}) {
		t.Fatal("未知型号或不完整能力不应命中")
	}
	value := int64(0)
	preview, err := d.PreviewRhythmFit(ctx, &pb.RhythmFitPreview{Id: &id, ModeId: &mode.Id, ModelId: &value, Capabilities: fit.Capabilities})
	check(err)
	if !preview.Matched {
		t.Fatal("应保留历史零型号主键")
	}
	save := &pb.RhythmLevelInput{Id: &id, ModeId: &mode.Id, Code: "one", Name: "档位", StaticRate: 6, Segments: []*pb.RhythmSegment{{Position: 1, RateTenths: 40, DurationMinutes: 3}, {Position: 2, RateTenths: 50, DurationMinutes: 2}}}
	level, err := d.SaveRhythmLevel(ctx, save)
	check(err)
	save.LevelId = &level.Id
	unchanged, err = d.SaveRhythmLevel(ctx, save)
	check(err)
	if len(unchanged.ChangedFields) != 0 {
		t.Fatal("重复提交档位应保留原分段")
	}
	save.Name = "已修改"
	save.Segments[0].DurationMinutes = 5
	update, err := d.SaveRhythmLevel(ctx, save)
	check(err)
	if len(update.ChangedFields) != 2 || detail(id).Categories[0].Modes[0].Levels[0].TotalMinutes != 7 {
		t.Fatal("编辑档位应同步更新分段和视图")
	}
	save.Segments[0].DurationMinutes = 3
	_, err = d.SaveRhythmLevel(ctx, save)
	check(err)
	save.Segments[1].Position = 3
	if _, err = d.SaveRhythmLevel(ctx, save); status.Code(err) != codes.InvalidArgument {
		t.Fatal("非法段号不应覆盖旧值")
	}
	save.Segments[1].Position = 2
	base := detail(id)
	models, caps, files := RhythmRefs(base)
	if !slices.Equal(models, []int64{-7, 0}) || len(caps) != 2 || !slices.Equal(files, []string{"71", "72"}) {
		t.Fatal("资料引用不完整")
	}
	// 验证复制后的各级主键独立，静态和动态值均保留。
	assertClone := func(parent, copy *pb.RhythmVersionDetail) {
		t.Helper()
		c := copy.Categories[0]
		m := c.Modes[0]
		l := m.Levels[0]
		if c.Id == parent.Categories[0].Id || m.Id == mode.Id || l.Id == level.Id || l.TotalMinutes != 5 || l.StaticRate != 6 || len(l.PayloadHex) != 14 || l.PayloadHex[2:] != "010228033202" || !RhythmFit(m, &value, fit.Capabilities) {
			t.Fatal("复制未独立分配主键或档位和适配条件丢失")
		}
	}
	copied := create("1", &id)
	clone := detail(copied)
	assertClone(base, clone)
	save.Id = &copied
	if _, err = d.SaveRhythmLevel(ctx, save); err == nil {
		t.Fatal("禁止跨版本更新")
	}
	_, err = tx.ExecContext(ctx, "UPDATE rhythm.release_version SET status='published' WHERE id=$1", id)
	check(err)
	published := detail(id)
	if !published.Categories[0].Frozen || detail(copied).Categories[0].Frozen {
		t.Fatal("发布不能冻结其他可编辑草稿")
	}
	branch := create("2", &id)
	if detail(branch).Categories[0].Id != cat.Id {
		t.Fatal("冻结分类应该复用")
	}
	order := int32(-2)
	change := &pb.RhythmCategoryUpdate{Id: &branch, CategoryId: &cat.Id, SortOrder: &order}
	_, err = d.UpdateRhythmCategory(ctx, change)
	check(err)
	change.Content = &pb.RhythmCategoryContent{Name: "新名称"}
	if _, err = d.UpdateRhythmCategory(ctx, change); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("冻结修订不能直接改动")
	}
	revised, err := d.ReviseRhythmCategory(ctx, &pb.RhythmCategoryTarget{Id: &branch, CategoryId: &cat.Id})
	check(err)
	change.CategoryId = &revised.Id
	_, err = d.UpdateRhythmCategory(ctx, change)
	check(err)
	revisedView := detail(branch)
	assertClone(published, revisedView)
	if revisedView.Categories[0].SortOrder != -2 || revisedView.Categories[0].Name != "新名称" || detail(id).Categories[0].Name != "分类" {
		t.Fatal("新修订污染已发布目录")
	}
	newMode := revisedView.Categories[0].Modes[0]
	cleared := &pb.RhythmFitInput{Id: &branch, ModeId: &newMode.Id}
	_, err = d.SetRhythmFit(ctx, cleared)
	check(err)
	if !RhythmFit(detail(branch).Categories[0].Modes[0], nil, nil) {
		t.Fatal("空清单应清除全部适配限制")
	}
	_, err = d.RemoveRhythmLevel(ctx, &pb.RhythmLevelTarget{Id: &branch, LevelId: &newMode.Levels[0].Id})
	check(err)
	_, err = d.RemoveRhythmMode(ctx, &pb.RhythmModeTarget{Id: &branch, ModeId: &newMode.Id})
	check(err)
	_, err = d.RemoveRhythmCategory(ctx, &pb.RhythmCategoryTarget{Id: &branch, CategoryId: &revised.Id})
	check(err)
	if len(detail(branch).Categories) != 0 {
		t.Fatal("目录移除失败")
	}
}
