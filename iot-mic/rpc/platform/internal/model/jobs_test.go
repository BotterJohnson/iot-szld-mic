package model

import (
	"testing"
	"time"
)

// TestJobCron 严格五段式语法、日历边界、时区与夏令时跳过均需在未来产生合法时间。
func TestJobCron(t *testing.T) {
	after := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	for _, tc := range []struct{ expr, zone, want string }{
		{"*/15 8-18/2 * * 1-5", "Asia/Shanghai", "2027-01-01T00:00:00Z"},
		{"10,25 0 * * 7", "UTC", "2027-01-03T00:10:00Z"},
		{"0 0 29 2 *", "UTC", "2028-02-29T00:00:00Z"},
		{"0 0 31 2 0", "UTC", "2027-02-07T00:00:00Z"},
		{"5/20 * * * *", "UTC", "2027-01-01T00:05:00Z"},
		{"0 0 31 2 *", "UTC", ""},
		{"0 0 * * *", "Mars/Unknown", ""},
		{"0 0 * * *", "Local", ""},
	} {
		got, err := NextJobTime(tc.expr, tc.zone, after)
		if tc.want == "" {
			if err == nil {
				t.Fatalf("应拒绝 %q", tc.expr)
			}
			continue
		}
		if err != nil || got.UTC().Format(time.RFC3339) != tc.want {
			t.Fatalf("Cron %q 得到 %v, %v", tc.expr, got, err)
		}
	}
	for _, s := range []string{"", "0 * * *", "* * * * * *", "0 24 * * *", "*/0 * * * *", "0 1-0 * * *", "60 * * * *", "0 0 0 1 *", "0 0 1 13 *", "0 0 1 1 8", "0  0 1 1 1", "0 0 * * sun", "1, * * * *", "@hourly", "0 0 * * -1", "0 0 * * +1", "5/1/1 * * * *"} {
		if _, err := NextJobTime(s, "UTC", after); err == nil {
			t.Fatalf("未拒绝错误表达式 %q", s)
		}
	}
	got, err := NextJobTime("30 2 * * *", "America/New_York", time.Date(2026, 3, 8, 6, 0, 0, 0, time.UTC))
	if err != nil || got.UTC().Format(time.RFC3339) != "2026-03-09T06:30:00Z" {
		t.Fatal("未跳过夏令时不存在的时刻")
	}
}
