package logic

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestPlatformMonitor 只访问回环替身，检查服务中断、恢复、缺失、过期数据与错误脱敏。
func TestPlatformMonitor(t *testing.T) {
	const now int64 = 1900000000
	// 固定采集时间不随查询时间推进，模拟历史值滞留。
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/api/v1/query") || !strings.Contains(r.URL.Query().Get("query"), "timestamp(") {
			t.Error("未读取实际采集时间")
		}
		if strings.HasPrefix(r.URL.Path, "/bad/") {
			w.WriteHeader(500)
			fmt.Fprint(w, "SECRET_PROM")
			return
		}
		state := "0"
		if strings.HasPrefix(r.URL.Path, "/recovered/") {
			state = "1"
		}
		fmt.Fprintf(w, `{"status":"success","data":{"resultType":"vector","result":[
 {"metric":{"service":"gateway","job":"iot-mic"},"value":[1900000000,"%s"]},
 {"metric":{"service":"gateway","job":"iot-mic","sample":"time"},"value":[1900000000,"1899999990"]},
 {"metric":{"service":"identity","job":"iot-mic"},"value":[1900000000,"1"]},
 {"metric":{"service":"identity","job":"iot-mic","sample":"time"},"value":[1900000000,"1899999800"]},
 {"metric":{"service":"SECRET_SERVICE","job":"other"},"value":[1900000000,"1"]}
 ]}}`, state)
	}))
	defer server.Close()
	for path, want := range map[string]string{"": "down", "/recovered": "up"} {
		v, err := observeServices(t.Context(), server.URL+path, time.Unix(now, 0))
		if err != nil || len(v.Items) != 6 || v.Items[0].State != want || v.Items[1].State != "unknown" || v.Items[2].State != "unknown" || strings.Contains(v.String(), "SECRET") {
			t.Fatal("采集状态错误", err)
		}
	}
	if _, err := observeServices(t.Context(), server.URL+"/bad", time.Unix(now, 0)); status.Code(err) != codes.Unavailable || strings.Contains(err.Error(), "SECRET") {
		t.Fatal("监控故障未正确分类")
	}
}
