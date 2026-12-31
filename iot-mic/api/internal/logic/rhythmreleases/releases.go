package rhythmreleases

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// releaseID 仅对已提供的编号格式化，保留合法的零值。
func releaseID(id *int64) *string {
	if id == nil {
		return nil
	}
	s := strconv.FormatInt(*id, 10)
	return &s
}

// releaseResult 仅在操作目标与服务返回一致时记录实际变化，不把版本内容写入审计。
func releaseResult(ctx context.Context, id int64, v *rhythm.RhythmReleaseResult, err error) (types.RhythmReleaseResult, error) {
	if err != nil {
		return types.RhythmReleaseResult{}, err
	}
	if v == nil || v.Id != id || v.Status != "published" && v.Status != "disabled" {
		return types.RhythmReleaseResult{}, status.ErrUnavailable
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: v.ChangedFields})
	return types.RhythmReleaseResult{
		Id: strconv.FormatInt(id, 10), Version: v.Version, Status: v.Status, IsDefault: v.IsDefault,
		PreviousDefaultId: releaseID(v.PreviousDefaultId), DisabledId: releaseID(v.DisabledId),
	}, nil
}
