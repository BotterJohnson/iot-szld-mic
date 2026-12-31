// Package avatarkey 统一身份与平台服务对头像对象归属的校验。
package avatarkey

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"strings"
)

// prefix 按账号所属端和完整有符号 ID 隔离对象，兼容历史的零值和负数。
func prefix(client string, targetID int64) string {
	return "avatars/" + client + "/" + strconv.FormatInt(targetID, 10) + "/"
}

// New 每次生成不同的头像对象键，替换头像时不覆盖旧对象。
func New(client string, targetID int64) string {
	var nonce [16]byte
	rand.Read(nonce[:])
	return prefix(client, targetID) + hex.EncodeToString(nonce[:])
}

// Valid 核对目标端、账号和随机后缀，实际文件可读性还需由平台核对元数据。
func Valid(client string, targetID int64, key string) bool {
	if client != "web" && client != "mini" {
		return false
	}
	tail, ok := strings.CutPrefix(key, prefix(client, targetID))
	if !ok || len(tail) != 32 {
		return false
	}
	for _, digit := range tail {
		if !(digit >= 'a' && digit <= 'f' || digit >= '0' && digit <= '9') {
			return false
		}
	}
	return true
}
