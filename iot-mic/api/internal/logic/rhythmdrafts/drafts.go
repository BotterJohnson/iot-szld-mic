package rhythmdrafts

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// decimal 主键按十进制字符串返回，保留历史零值和负数。
func decimal(id int64) string { return strconv.FormatInt(id, 10) }

// VersionSummary 将分页条目转换为管理端展示结构。
func VersionSummary(v *rhythm.RhythmVersionSummary) types.RhythmVersionSummary {
	return types.RhythmVersionSummary{
		Id: decimal(v.Id), Version: v.Version,
		Name:   v.Name,
		Status: v.Status, IsDefault: v.IsDefault, PublishedAt: v.PublishedAt,
	}
}

// VersionDetail 逐级转换目录及适配约束，保留稳定主键，空清单统一返回数组。
func VersionDetail(v *rhythm.RhythmVersionDetail) (types.RhythmVersionDetail, error) {
	var empty types.RhythmVersionDetail
	if v == nil {
		return empty, status.ErrUnavailable
	}
	out := types.RhythmVersionDetail{
		Id: decimal(v.Id), Version: v.Version,
		Name:   v.Name,
		Status: v.Status, IsDefault: v.IsDefault, PublishedAt: v.PublishedAt,
		Categories: make([]types.RhythmCategoryView, 0, len(v.Categories)),
	}
	for _, c := range v.Categories {
		if c == nil {
			return empty, status.ErrUnavailable
		}
		cat := types.RhythmCategoryView{
			Id: decimal(c.Id), Code: c.Code, Revision: c.Revision,
			Frozen: c.Frozen,
			Name:   c.Name, NameEn: c.NameEn,
			Icon: draftMedia(c.Icon), SortOrder: c.SortOrder,
			Modes: make([]types.RhythmModeView, 0, len(c.Modes)),
		}
		for _, m := range c.Modes {
			if m == nil {
				return empty, status.ErrUnavailable
			}
			mode := types.RhythmModeView{
				Id: decimal(m.Id), Code: m.Code,
				Name: m.Name, NameEn: m.NameEn,
				Icon: draftMedia(m.Icon), Background: draftMedia(m.Background), SortOrder: m.SortOrder,
				ModelIds:     make([]string, 0, len(m.ModelIds)),
				Capabilities: append([]string{}, m.Capabilities...),
				Levels:       make([]types.RhythmLevelView, 0, len(m.Levels)),
			}
			for _, id := range m.ModelIds {
				mode.ModelIds = append(mode.ModelIds, decimal(id))
			}
			for _, l := range m.Levels {
				if l == nil {
					return empty, status.ErrUnavailable
				}
				level := types.RhythmLevelView{
					Id: decimal(l.Id), Code: l.Code,
					Name: l.Name, NameEn: l.NameEn, StaticRate: l.StaticRate, SortOrder: l.SortOrder,
					Segments:     make([]types.RhythmSegment, 0, len(l.Segments)),
					TotalMinutes: l.TotalMinutes, PrescriptionNo: l.PrescriptionNo, PayloadHex: l.PayloadHex,
				}
				for _, seg := range l.Segments {
					if seg == nil {
						return empty, status.ErrUnavailable
					}
					level.Segments = append(level.Segments, types.RhythmSegment{Position: seg.Position, RateTenths: seg.RateTenths, DurationMinutes: seg.DurationMinutes})
				}
				mode.Levels = append(mode.Levels, level)
			}
			cat.Modes = append(cat.Modes, mode)
		}
		out.Categories = append(out.Categories, cat)
	}
	return out, nil
}

// draftResult 核对版本归属，只审计业务返回的实际变更字段，不保存正文。
func draftResult(ctx context.Context, version string, v *rhythm.RhythmDraftResult, err error) (types.RhythmDraftResult, error) {
	if err != nil {
		return types.RhythmDraftResult{}, err
	}
	if v == nil || version != "" && decimal(v.VersionId) != version || version == "" && v.Id != v.VersionId {
		return types.RhythmDraftResult{}, status.ErrUnavailable
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: v.ChangedFields})
	return types.RhythmDraftResult{Id: decimal(v.Id), VersionId: decimal(v.VersionId)}, nil
}

// segments 按客户端原顺序转换，不隐藏断号或重复项。
func segments(values []types.RhythmSegment) []*rhythm.RhythmSegment {
	out := make([]*rhythm.RhythmSegment, 0, len(values))
	for _, s := range values {
		out = append(out, &rhythm.RhythmSegment{Position: s.Position, RateTenths: s.RateTenths, DurationMinutes: s.DurationMinutes})
	}
	return out
}

// draftMedia 仅允许空串和规范的文件主键，隔离迁移数据中可能存在的临时签名或内部地址。
func draftMedia(raw string) string {
	if _, err := request.ParseID(raw); err != nil {
		return ""
	}
	return raw
}
