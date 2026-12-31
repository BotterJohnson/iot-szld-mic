// Package deviceops 将受信授权和类型明确的运维参数转发给设备服务。
package deviceops

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

var requestKey = regexp.MustCompile("^[a-zA-Z0-9_:.\\-]{1,100}$")

// validPage 在调用设备服务前限定分页大小。
func validPage(page, size int32) bool { return page > 0 && size > 0 && size <= 100 }

// validText 拒绝空内容、无效编码和超过两千字符的人工记录。
func validText(raw string) bool {
	return utf8.ValidString(raw) && strings.TrimSpace(raw) != "" && utf8.RuneCountInString(raw) <= 2000 && !strings.ContainsRune(raw, 0)
}

// items 保持空数组并拒绝设备服务返回的无效项。
func items[A, B any](list []*A, convert func(*A) B) ([]B, error) {
	out := make([]B, 0, len(list))
	for _, entry := range list {
		if entry == nil {
			return nil, status.ErrUnavailable
		}
		out = append(out, convert(entry))
	}
	return out, nil
}

// mapSnapshot 展示有权读取的设备快照，无记录时 reported 为 false。
func mapSnapshot(v *device.OpsSnapshot) types.OpsSnapshot {
	return types.OpsSnapshot{
		Reported:          v.Reported,
		Connectivity:      v.Connectivity,
		LastHeartbeatAtMs: v.LastHeartbeatAtMs,
		LastReportedAtMs:  v.LastReportedAtMs,
		StateEventAtMs:    v.StateEventAtMs,
		HardwareCode:      v.HardwareCode,
		FirmwareVersion:   v.FirmwareVersion,
		UsageState:        v.UsageState,
		RawRunStatus:      v.RawRunStatus,
		ModeValue:         v.ModeValue,
		FrequencyHz:       v.FrequencyHz,
		ReportedSeconds:   v.ReportedSeconds,
		Light:             v.Light,
		Sound:             v.Sound,
	}
}

// mapHeartbeat 心跳采样的实际接收时刻和相邻真实心跳间隔。
func mapHeartbeat(v *device.OpsHeartbeat) types.OpsHeartbeat {
	return types.OpsHeartbeat{
		ReceivedAtMs:    v.ReceivedAtMs,
		GapMs:           v.GapMs,
		HardwareCode:    v.HardwareCode,
		FirmwareVersion: v.FirmwareVersion,
	}
}

// mapPeriod 在线、离线或未知区间与查询窗口的交集。
func mapPeriod(v *device.OpsPeriod) types.OpsPeriod {
	return types.OpsPeriod{
		State:  v.State,
		FromMs: v.FromMs,
		ToMs:   v.ToMs,
	}
}

// mapSession 展示使用时段和结束证据。
func mapSession(v *device.OpsSession) types.OpsSession {
	return types.OpsSession{
		Id:          strconv.FormatInt(v.Id, 10),
		StartedAtMs: v.StartedAtMs,
		EndedAtMs:   v.EndedAtMs,
		Status:      v.Status,
		ModeValue:   v.ModeValue,
		EndReason:   v.EndReason,
	}
}

// mapCommand 标明指令实际发送与应答证据，缺少应答时无 ackAtMs。
func mapCommand(v *device.OpsCommand) types.OpsCommand {
	return types.OpsCommand{
		Id:          strconv.FormatInt(v.Id, 10),
		RequestId:   v.RequestId,
		Command:     v.Command,
		Status:      v.Status,
		CreatedAtMs: v.CreatedAtMs,
		SentAtMs:    v.SentAtMs,
		AckAtMs:     v.AckAtMs,
		Reason:      v.Reason,
	}
}

// mapFault 展示人工故障、状态和结案证据。
func mapFault(v *device.OpsFault) types.OpsFault {
	return types.OpsFault{
		Id:          strconv.FormatInt(v.Id, 10),
		Description: v.Description,
		Status:      v.Status,
		CreatedAtMs: v.CreatedAtMs,
		ClosedAtMs:  v.ClosedAtMs,
		Resolution:  v.Resolution,
	}
}

// mapRepair 展示故障维修过程记录。
func mapRepair(v *device.OpsRepair) types.OpsRepair {
	return types.OpsRepair{
		Id:          strconv.FormatInt(v.Id, 10),
		Detail:      v.Detail,
		CreatedAtMs: v.CreatedAtMs,
	}
}
