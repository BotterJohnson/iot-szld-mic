package model

import (
	"strings"
	"testing"
)

// TestPublishedSelection 验证数字段、等值文本、极大版本和异常回落，历史零编号不表示缺失。
func TestPublishedSelection(t *testing.T) {
	many := strings.Repeat("9", 58) + ".01"
	rows := []releaseEntry{
		{id: 0, version: "2.0", isDefault: true},
		{id: -8, version: "1.9"},
		{id: 9, version: "1.10"},
		{id: 10, version: "1.10.0.0"},
		{id: 11, version: "2.1.0.3"},
		{id: 12, version: many},
	}
	// 不使用 map，避免相等数字段的排序受输入顺序影响。
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"", 0}, {"1.0", 0}, {"1.9", -8}, {"1.9.99", -8}, {"1.10", 9}, {"1.10.0.0", 10},
		{"2.0.000.000", 0}, {"02.01.0.03", 11}, {"2.1.0.2", 0}, {many, 12},
		{"1.a", 0}, {"1.10 ", 0}, {"3", 0}, {"3.1.0.0.0", 0}, {"３.０", 0}, {strings.Repeat("9", 63) + ".0", 0},
	} {
		entry, err := selectEntry(rows, tc.input)
		if err != nil || entry.id != tc.want {
			t.Errorf("选版不符合预期，请求 %q，期望编号 %d", tc.input, tc.want)
		}
	}
	if _, err := selectEntry(nil, "2.0"); err == nil {
		t.Fatal("无可用版本应拒绝选版")
	}
	if _, err := selectEntry(rows[1:], "bad"); err == nil {
		t.Fatal("无默认版本不能伪造回落结果")
	}
}
