package svc

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/internal/gatewayauth"
)

// TrustedGateway 限制上报、领取和进度回传为认证过的设备通信网关。
func TrustedGateway(ctx context.Context) bool { return gatewayauth.TrustedGateway(ctx) }
