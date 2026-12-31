package avatarkey

import (
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

// ValidToken 只接收独立随机生成的 32 字节令牌的小写十六进制编码。
func ValidToken(token string) bool {
	if len(token) != 64 {
		return false
	}
	for _, ch := range token {
		if !(ch >= 'a' && ch <= 'f' || ch >= '0' && ch <= '9') {
			return false
		}
	}
	return true
}

// PublicURL 固定使用服务配置的来源和头像路径，不能使用请求头或外部参数决定域名。
func PublicURL(token string) (string, error) {
	if !ValidToken(token) {
		return "", errors.New("头像令牌无效")
	}
	origin, err := localdev.AvatarPublicURL()
	if err != nil {
		return "", err
	}
	origin.Path = "/media/avatars/" + token
	return origin.String(), nil
}

// Token 仅解析与当前配置逐字一致的完整地址，拒绝额外参数、片段和编码变体。
func Token(raw string) (string, error) {
	invalid := errors.New("头像地址无效")
	if len(raw) < 64 {
		return "", invalid
	}
	token := raw[len(raw)-64:]
	expected, err := PublicURL(token)
	if err != nil || expected != raw {
		return "", invalid
	}
	return token, nil
}
