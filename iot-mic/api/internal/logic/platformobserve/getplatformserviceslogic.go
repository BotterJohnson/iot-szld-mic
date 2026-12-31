package platformobserve

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// GetPlatformServices 查看服务采集状态。
func GetPlatformServices(ctx context.Context, s *svc.ServiceContext, actor int64) (types.PlatformServiceList, error) {
	var out types.PlatformServiceList
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.GetPlatformServices(ctx, &platform.PlatformStatusQuery{ActorId: actor})
	if err != nil {
		return out, err
	}
	names := []string{"gateway", "identity", "device", "rhythm", "platform", "integration"}
	if len(data.GetItems()) != len(names) {
		return out, status.ErrUnavailable
	}
	out.QueriedAtMs = data.QueriedAtMs
	for i, item := range data.Items {
		if item.GetService() != names[i] || item.State != "unknown" && item.State != "up" && item.State != "down" {
			return types.PlatformServiceList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.PlatformServiceItem{Service: item.Service, State: item.State, SampledAtMs: item.SampledAtMs})
	}
	return out, nil
}
