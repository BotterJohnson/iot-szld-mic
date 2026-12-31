package localdev_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	_ "github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/zeromicro/go-zero/core/logx"
)

// TestBeijingTime 同一时刻在北京时间跨年，默认日志携带东八区偏移，Unix 秒不变。
func TestBeijingTime(t *testing.T) {
	instant := time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)
	local := instant.Local()
	if local.Location().String() != "Asia/Shanghai" || local.Format(time.RFC3339) != "2027-01-01T00:00:00+08:00" || local.Unix() != instant.Unix() {
		t.Errorf("业务日期或时刻错误，当前时区 %s", local.Location())
	}

	var logs bytes.Buffer
	previous := logx.Reset()
	defer logx.SetWriter(previous)
	logx.SetWriter(logx.NewWriter(&logs))
	logx.Info("时区检查")
	var entry struct {
		Timestamp string `json:"@timestamp"`
	}
	if json.Unmarshal(logs.Bytes(), &entry) != nil || !strings.HasSuffix(entry.Timestamp, "+08:00") {
		t.Fatal("应用日志缺少北京时间偏移")
	}
}
