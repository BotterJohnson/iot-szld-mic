// Package password 统一 Web 密码初始化和登录校验使用的 Argon2id 摘要。
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// RFC 9106 第 4 节的低内存方案。参数由服务固定，避免异常摘要指定任意资源用量。
const (
	memoryKiB = 64 * 1024
	passes    = 3
	lanes     = 4
	saltSize  = 16
	keySize   = 32
)

var (
	prefix   = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, memoryKiB, passes, lanes)
	encoding = base64.RawStdEncoding.Strict()
	slots    = make(chan struct{}, 2)
)

// Hash 为每个账号独立生成随机盐，并将参数、盐和摘要一起存成 PHC 字符串。
func Hash(plain string) (string, error) {
	if plain == "" {
		return "", errors.New("口令不能为空")
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return prefix + encoding.EncodeToString(salt) + "$" + encoding.EncodeToString(derive(plain, salt)), nil
}

// Usable 校验当前登录流程是否支持此摘要，检查管理员资格时不需要用户明文口令。
func Usable(hash string) bool {
	_, _, ok := decode(hash)
	return ok
}

// Verify 对未知账号、缺失或损坏的摘要也执行一次等成本计算，比较后统一拒绝。
func Verify(hash, plain string) bool {
	salt, key, valid := decode(hash)
	if !valid {
		salt = make([]byte, saltSize)
		key = make([]byte, keySize)
	}
	return subtle.ConstantTimeCompare(derive(plain, salt), key) == 1 && valid
}

// decode 只接受本服务写入的长度和参数，解析前先限制输入大小。
func decode(hash string) ([]byte, []byte, bool) {
	if len(hash) != len(prefix)+encoding.EncodedLen(saltSize)+1+encoding.EncodedLen(keySize) || !strings.HasPrefix(hash, prefix) {
		return nil, nil, false
	}
	encodedSalt, encodedKey, ok := strings.Cut(hash[len(prefix):], "$")
	if !ok {
		return nil, nil, false
	}
	salt, errSalt := encoding.DecodeString(encodedSalt)
	key, errKey := encoding.DecodeString(encodedKey)
	return salt, key, errSalt == nil && errKey == nil && len(salt) == saltSize && len(key) == keySize
}

// derive 限制每个进程同时计算两份摘要，避免登录突发时并发分配过多内存。
func derive(plain string, salt []byte) []byte {
	slots <- struct{}{}
	key := argon2.IDKey([]byte(plain), salt, passes, memoryKiB, lanes, keySize)
	<-slots
	return key
}
