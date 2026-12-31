package location

import (
	"testing"
	"time"
)

// TestLocationDisabled 未配服务时既不自动执行，也不把手动定位伪装为成功。
func TestLocationDisabled(t *testing.T) {
	t.Setenv("IOT_LOCATION_AUTO", "true")
	t.Setenv("IOT_LOCATION_URL", "")
	t.Setenv("IOT_LOCATION_TOKEN", "")
	s := New(nil)
	if s.provider != nil || s.automatic {
		t.Fatal("未配置定位服务时应禁用外部调用")
	}
	s.Run(t.Context())
}

// TestLocationTime 北京时间跨月边界不根据宿主机时区计算，计划不能落在过去。
func TestLocationTime(t *testing.T) {
	instant := time.Date(2026, 8, 31, 16, 0, 0, 0, time.UTC)
	start, end := monthWindow(instant)
	if !start.Equal(instant) || end.Day() != 1 || end.Month() != time.October || end.Hour() != 0 {
		t.Fatal("按北京时间计算的月窗口不正确")
	}
	late := instant.AddDate(0, 0, -11)
	next := nextSchedule(late, instant, 5)
	if !next.Equal(instant.AddDate(0, 0, 4)) {
		t.Fatal("补执行后应跳过整段过期计划并保留原计划时刻")
	}
}
