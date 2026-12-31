package svc

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// distinct 只向下游提交一份相同主键或编码，不改变原目录的排序。
func distinct[T comparable](values []T) []T {
	seen := make(map[T]bool, len(values))
	var out []T
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// ValidateRhythmRefs 对已配置的引用逐类核对，跨服务故障时拒绝发布或新增关联。
func (s *ServiceContext) ValidateRhythmRefs(ctx context.Context, models []int64, caps, files []string) error {
	var ids []int64
	for _, raw := range distinct(files) {
		if raw == "" {
			continue
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || strconv.FormatInt(id, 10) != raw {
			return status.Error(codes.InvalidArgument, "律动媒体主键无效")
		}
		ids = append(ids, id)
	}
	unavailable := status.Error(codes.Unavailable, "无法核验律动引用")
	if len(models)+len(caps) > 0 {
		if s.Device == nil {
			return unavailable
		}
		check, err := s.Device.ValidateRhythmReferences(ctx, &device.RhythmReferences{ModelIds: distinct(models), Capabilities: distinct(caps)})
		if err != nil || check == nil {
			return unavailable
		}
		if !check.Valid {
			return status.Error(codes.FailedPrecondition, "型号或能力不可用")
		}
	}
	if len(ids) > 0 {
		if s.Platform == nil {
			return unavailable
		}
		check, err := s.Platform.ValidateRhythmMedia(ctx, &platform.RhythmMediaQuery{FileIds: ids})
		if err != nil || check == nil {
			return unavailable
		}
		if !check.Valid {
			return status.Error(codes.FailedPrecondition, "律动媒体未核验或已停用")
		}
	}
	return nil
}
