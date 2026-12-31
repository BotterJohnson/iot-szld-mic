package logic

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// 固定 PromQL 同时查询采集值与真实样本时间。即时向量自身的时间戳是求值时间。
const serviceQuery = `up{job="iot-mic"} or label_replace(timestamp(up{job="iot-mic"}), "sample", "time", "job", "iot-mic")`

var monitorUnavailable = status.Error(codes.Unavailable, "服务监控暂不可用")

// serviceVector 仅解析采集任务、服务、样本类型及值，不回传实例地址和其他标签。
type serviceVector struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric struct{ Service, Job, Sample string } `json:"metric"`
			Value  []json.RawMessage                     `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

// serviceSample 同一服务重复、缺失或不合规的样本均按未知处理。
type serviceSample struct {
	at    *int64
	state string
	bad   bool
}

// collect 区分原始 up 指标和 timestamp 返回的 Unix 秒。
func (v *serviceSample) collect(label string, data []json.RawMessage) {
	var raw string
	if len(data) != 2 || json.Unmarshal(data[1], &raw) != nil {
		v.bad = true
		return
	}
	switch label {
	case "time":
		sec, err := strconv.ParseFloat(raw, 64)
		if v.at != nil || err != nil || math.IsNaN(sec) || sec <= 0 || sec > 253402300799 {
			v.bad = true
			return
		}
		n := int64(sec * 1000)
		v.at = &n
	case "":
		if v.state != "" {
			v.bad = true
			return
		}
		switch raw {
		case "1":
			v.state = "up"
		case "0":
			v.state = "down"
		default:
			v.bad = true
		}
	default:
		v.bad = true
	}
}

// observeServices 仅按需查询一个固定数据源。限时、限制响应大小，不转发身份头或跟随重定向。
func observeServices(ctx context.Context, endpoint string, now time.Time) (*pb.PlatformServiceList, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/api/v1/query?query="+url.QueryEscape(serviceQuery), nil)
	if err != nil {
		return nil, monitorUnavailable
	}
	client := http.Client{Timeout: 650 * time.Millisecond,
		// 禁止数据源重定向到其他服务。
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	rsp, err := client.Do(req)
	if err != nil {
		return nil, monitorUnavailable
	}
	defer rsp.Body.Close()
	if rsp.StatusCode != http.StatusOK {
		return nil, monitorUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(rsp.Body, 65537))
	var vector serviceVector
	if err != nil || len(raw) > 65536 || json.Unmarshal(raw, &vector) != nil || vector.Status != "success" || vector.Data.ResultType != "vector" || vector.Data.Result == nil {
		return nil, monitorUnavailable
	}
	services := []string{"gateway", "identity", "device", "rhythm", "platform", "integration"}
	samples := make(map[string]*serviceSample, len(services))
	for _, name := range services {
		samples[name] = &serviceSample{}
	}
	for _, entry := range vector.Data.Result {
		if sample := samples[entry.Metric.Service]; entry.Metric.Job == "iot-mic" && sample != nil {
			sample.collect(entry.Metric.Sample, entry.Value)
		}
	}
	out := &pb.PlatformServiceList{QueriedAtMs: now.UnixMilli()}
	for _, name := range services {
		value := samples[name]
		item := &pb.PlatformServiceItem{Service: name, State: "unknown"}
		if !value.bad && value.at != nil && value.state != "" {
			age := out.QueriedAtMs - *value.at
			if age >= -5000 && age <= 90000 {
				item.State = value.state
				item.SampledAtMs = value.at
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
