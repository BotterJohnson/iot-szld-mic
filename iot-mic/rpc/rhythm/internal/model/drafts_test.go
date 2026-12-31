package model

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// TestDraftLevelCheck 逐项校验档位分段，不能把非法时长计入总时长。
func TestDraftLevelCheck(t *testing.T) {
	valid := []*pb.RhythmSegment{{Position: 1, RateTenths: 10, DurationMinutes: 1}, {Position: 2, RateTenths: 80, DurationMinutes: 255}}
	got := CheckRhythmLevel(4, valid)
	if !got.Valid || got.TotalMinutes != 256 || len(got.Issues) != 0 {
		t.Fatal("边界分段应有效")
	}
	valid[1] = &pb.RhythmSegment{Position: 3, RateTenths: 81, DurationMinutes: 0}
	got = CheckRhythmLevel(4, valid)
	if got.Valid || got.TotalMinutes != 0 || len(got.Issues) != 3 || got.Issues[0].Index != 2 || got.Issues[0].Field != "position" || got.Issues[1].Field != "rateTenths" || got.Issues[2].Field != "durationMinutes" {
		t.Fatal("分段问题未逐项定位")
	}
	for _, bad := range [][]*pb.RhythmSegment{nil, {nil}, make([]*pb.RhythmSegment, 65)} {
		if CheckRhythmLevel(1, bad).Valid {
			t.Fatal("不合法的段数或空段")
		}
	}
}

// TestDraftFit 对照未知型号、限制列表以及缺失的必需能力。
func TestDraftFit(t *testing.T) {
	id := int64(0)
	m := &pb.RhythmModeView{ModelIds: []int64{-1, 0}, Capabilities: []string{"mode_control", "dynamic_frequency"}}
	if RhythmFit(m, nil, m.Capabilities) || RhythmFit(m, &id, []string{"mode_control"}) || !RhythmFit(m, &id, m.Capabilities) {
		t.Fatal("型号与能力必须同时满足")
	}
	if !RhythmFit(&pb.RhythmModeView{}, nil, nil) || RhythmFit(nil, nil, nil) {
		t.Fatal("空限制与不存在的模式应区分")
	}
}
