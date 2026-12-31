package rhythmexecute

import (
	"context"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// grant 仅将当前动作覆盖的目标设备交给律动服务，禁止转发其他设备与角色信息。
func grant(ctx context.Context, actor int64, raw string) (*rhythm.RhythmDeviceGrant, error) {
	id, err := request.ParseID(raw)
	if err != nil {
		return nil, err
	}
	access := admin.DeviceAccess(ctx)
	if actor <= 0 || access.GetActorId() != actor {
		return nil, status.ErrForbidden
	}
	for _, scope := range access.GetScopes() {
		if scope.GetAll() || slices.Contains(scope.GetDeviceIds(), id) {
			return &rhythm.RhythmDeviceGrant{ActorId: actor, DeviceId: &id, Granted: true}, nil
		}
	}
	return nil, status.ErrForbidden
}

// validProtocol 只接受设备服务支持的静态与动态律动指令。
func validProtocol(protocol string) bool {
	return protocol == "09C6" || protocol == "09CA"
}
