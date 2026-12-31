package gatewayauth

import (
	"context"
	"crypto/subtle"
	"google.golang.org/grpc/metadata"
	"os"
)

// TrustedGateway 只允许配置过独立凭据的内部通信网关上报，缺失或重复的凭据均拒绝。
func TrustedGateway(ctx context.Context) bool {
	secret := os.Getenv("IOT_DEVICE_GATEWAY_TOKEN")
	values := metadata.ValueFromIncomingContext(ctx, "x-device-gateway-token")
	return secret != "" && len(values) == 1 && subtle.ConstantTimeCompare([]byte(values[0]), []byte(secret)) == 1
}
