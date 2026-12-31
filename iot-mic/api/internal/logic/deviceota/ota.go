package deviceota

import (
	"context"
	"encoding/base64"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"strconv"
)

// decimal 在 HTTP 层统一使用十进制字符串表示主键。
func decimal(id int64) string { return strconv.FormatInt(id, 10) }

// optional 保留未关联批次或固件与历史零主键之间的差别。
func optional(id *int64) *string {
	if id == nil {
		return nil
	}
	v := decimal(*id)
	return &v
}

// changed 审计只接收服务端确定的字段名，禁止记录固件、图片和版本说明原文。
func changed(ctx context.Context, fields ...string) {
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: fields})
}

// saved 核对写回的主键，不允许路径资源与响应不符。
func saved(ctx context.Context, expected string, v *device.OtaSaved, err error, fields ...string) (types.OtaSaved, error) {
	if err != nil {
		return types.OtaSaved{}, err
	}
	if v == nil || expected != "" && decimal(v.Id) != expected {
		return types.OtaSaved{}, status.ErrUnavailable
	}
	changed(ctx, fields...)
	return types.OtaSaved{Id: decimal(v.Id)}, nil
}

// taskView 逐项转换任务主键并保留所有可选证据。
func taskView(v *device.OtaTaskView) (types.OtaTaskView, error) {
	if v == nil {
		return types.OtaTaskView{}, status.ErrUnavailable
	}
	out := types.OtaTaskView{Id: decimal(v.Id), Version: v.Version, Status: v.Status, Items: make([]types.OtaTargetView, 0, len(v.Items))}
	for _, x := range v.Items {
		if x == nil {
			return types.OtaTaskView{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.OtaTargetView{Id: decimal(x.Id), DeviceId: decimal(x.DeviceId), BatchId: optional(x.BatchId), SequenceNo: x.SequenceNo, BatchStatus: x.BatchStatus, Status: x.Status, Reason: x.Reason, Progress: x.Progress, Confirmation: x.Confirmation, TransferredAt: x.TransferredAt, ProtectedUntil: x.ProtectedUntil, ReportedAt: x.ReportedAt, ReportedVersion: x.ReportedVersion, OriginalVersion: x.OriginalVersion, ReviewedAt: x.ReviewedAt})
	}
	return out, nil
}

// upload 先限制解码长度，再由平台按固定业务用途验证文件内容、回读和摘要。
func upload(ctx context.Context, s *svc.ServiceContext, actor int64, purpose, name, data, sum string) (types.OtaStoredFile, error) {
	var out types.OtaStoredFile
	if name == "" || data == "" || len(data) > base64.StdEncoding.EncodedLen(2<<20) {
		return out, status.ErrBadRequest
	}
	content, err := base64.StdEncoding.Strict().DecodeString(data)
	if err != nil || len(content) == 0 || len(content) > 2<<20 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.StoreDeviceFile(ctx, &platform.StoreDeviceFileRequest{ActorId: actor, Purpose: purpose, Name: name, Content: content, Sha256: sum})
	if err != nil {
		return out, err
	}
	if v == nil || v.Size != int64(len(content)) || len(v.Sha256) != 64 || v.Mime == "" {
		return out, status.ErrUnavailable
	}
	changed(ctx, "file_id")
	return types.OtaStoredFile{Id: decimal(v.Id), Sha256: v.Sha256, Size: v.Size, Mime: v.Mime}, nil
}
