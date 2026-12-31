package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"go.opentelemetry.io/otel/propagation"
)

// commandEnvelope 只向受信通信网关提交已授权的通信编号、请求号和协议值。
type commandEnvelope struct {
	DeviceNo       string `json:"deviceNo"`
	RequestID      string `json:"requestId"`
	Command        string `json:"command"`
	ModeValue      *int32 `json:"modeValue,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	StaticRate     int32  `json:"staticRate,omitempty"`
	TotalMinutes   int32  `json:"totalMinutes,omitempty"`
	PrescriptionNo int32  `json:"prescriptionNo,omitempty"`
	PayloadHex     string `json:"payloadHex,omitempty"`
}

// commandEvidence 通信网关同步返回的证据，每个请求都必须匹配原始请求号。
type commandEvidence struct {
	DeviceNo       string `json:"deviceNo"`
	AckCode        string `json:"ackCode"`
	PrescriptionNo *int32 `json:"prescriptionNo"`
	RequestID      string `json:"requestId"`
	Status         string `json:"status"`
	SentAtMs       *int64 `json:"sentAtMs"`
	AckAtMs        *int64 `json:"ackAtMs"`
}

// opsGateway 持有单一运维配置的内部地址和凭据，不接受来自 Web 的目标地址。
type opsGateway struct{ endpoint, token string }

// commandGateway 禁止在没有可信端点或内部凭据时下发。明文仅允许本机回环联调。
func commandGateway() (opsGateway, error) {
	endpoint, token := os.Getenv("IOT_DEVICE_COMMAND_URL"), os.Getenv("IOT_DEVICE_GATEWAY_TOKEN")
	target, err := url.Parse(endpoint)
	if err != nil || token == "" || target.Hostname() == "" || target.User != nil || target.RawQuery != "" || target.Fragment != "" {
		return opsGateway{}, opsUnavailable
	}
	if target.Scheme != "https" && !(target.Scheme == "http" && (target.Hostname() == "127.0.0.1" || target.Hostname() == "::1" || target.Hostname() == "localhost")) {
		return opsGateway{}, opsUnavailable
	}
	return opsGateway{endpoint, token}, nil
}

var opsClient = &http.Client{
	Timeout: 750 * time.Millisecond,
	// 不向重定向目标转发凭据或重复提交设备指令。
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
}

// submit 只尝试一次分派，网关未给出匹配证据时保留结果未知，禁止轮询重发。
func (g opsGateway) submit(ctx context.Context, payload commandEnvelope) (*pb.OpsReceipt, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, opsUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, opsUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Gateway-Token", g.token)
	propagation.TraceContext{}.Inject(ctx, propagation.HeaderCarrier(req.Header))
	response, err := opsClient.Do(req)
	if err != nil {
		return nil, opsError(err)
	}
	defer response.Body.Close()
	// 上游等待超时只改变本次调用的错误分类，未取得设备超时证据时保留原流水。
	if response.StatusCode == http.StatusGatewayTimeout || response.StatusCode == http.StatusRequestTimeout {
		return nil, opsError(context.DeadlineExceeded)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, opsUnavailable
	}
	body, err = io.ReadAll(io.LimitReader(response.Body, 4097))
	if err != nil {
		return nil, opsError(err)
	}
	var evidence commandEvidence
	if len(body) > 4096 || json.Unmarshal(body, &evidence) != nil || evidence.RequestID != payload.RequestID {
		return nil, opsUnavailable
	}
	receipt := &pb.OpsReceipt{DeviceNo: payload.DeviceNo, RequestId: payload.RequestID, Status: evidence.Status, SentAtMs: evidence.SentAtMs, AckAtMs: evidence.AckAtMs, AckCode: evidence.AckCode, PrescriptionNo: evidence.PrescriptionNo}
	// 旧运维协议允许缺省回显编号。律动指令必须回显设备编号并提供与请求对应的应答证据。
	if payload.Command == "rhythm" && (evidence.DeviceNo != payload.DeviceNo || !model.MatchRhythmReceipt(payload.Protocol, payload.PrescriptionNo, receipt)) {
		return nil, opsUnavailable
	}
	if !validReceipt(receipt) {
		return nil, opsUnavailable
	}
	return receipt, nil
}

// dispatchCommand 先持久化幂等占位再执行外部调用。进程中断也能按原请求号回查，不能自动重试。
func dispatchCommand(ctx context.Context, s *svc.ServiceContext, a *pb.DeviceAccess, id int64, requestID, command string, mode *int32) (*pb.OpsCommand, error) {
	if !model.CanAccess(a, id) {
		return nil, opsMissing
	}
	if !opsRequestID.MatchString(requestID) || command == "mode" && (mode == nil || *mode < 0) {
		return nil, opsBad
	}
	gateway, err := commandGateway()
	if err != nil {
		return nil, err
	}
	key := command
	if mode != nil {
		key += ":" + strconv.FormatInt(int64(*mode), 10)
	}
	// 只允许首次登记且当前已启用对应能力的设备进入发送步骤。
	reservation, err := opsTx(ctx, s, false, func(o model.Operations) (*model.CommandReservation, error) {
		return o.Reserve(ctx, id, a.ActorId, requestID, key)
	})
	if err != nil {
		return nil, err
	}
	if !reservation.Fresh {
		return reservation.Command, nil
	}
	return gateway.deliver(ctx, s, id, commandEnvelope{DeviceNo: reservation.No, RequestID: requestID, Command: command, ModeValue: mode})
}

// deliver 只提交已在本地成功预留的新指令，确认设备证据前不改变流水状态。
func (g opsGateway) deliver(ctx context.Context, s *svc.ServiceContext, id int64, payload commandEnvelope) (*pb.OpsCommand, error) {
	receipt, err := g.submit(ctx, payload)
	if err != nil {
		return nil, err
	}
	// 可能已有来自内网回调的更新，回读最终状态而不是覆盖较新的证据。
	return opsTx(ctx, s, false, func(o model.Operations) (*pb.OpsCommand, error) {
		if _, err := o.Settle(ctx, receipt); err != nil {
			return nil, err
		}
		list, err := o.Commands(ctx, id, payload.RequestID, 1, 1)
		if err != nil {
			return nil, err
		}
		if len(list.Items) != 1 {
			return nil, model.ErrOpsConflict
		}
		return list.Items[0], nil
	})
}
