package localdev

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// Docker 仅由开发容器显式启用，普通本机进程继续使用原开发配置。
func Docker() bool {
	return os.Getenv("IOT_DOCKER_DEV") == "1"
}

// credential 容器只读对应进程注入的字段，缺少时不回退文件。本机只读固定配置文件。
func credential(key string) (string, error) {
	if Docker() {
		value := os.Getenv(key)
		if value == "" {
			return "", errors.New("缺少开发容器配置 " + key)
		}
		return value, nil
	}
	file, err := os.Open("../docker/.env")
	if err != nil {
		return "", errors.New("请在 iot-mic 目录运行并检查 docker/.env")
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var result string
	for scanner.Scan() {
		name, value, ok := strings.Cut(scanner.Text(), "=")
		if !ok || strings.TrimSpace(name) != key {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		result = value
	}
	if scanner.Err() != nil || result == "" {
		return "", errors.New("请检查 docker/.env 中的 " + key)
	}
	return result, nil
}

// RedisPassword 仅向本地身份服务提供当前开发环境的 Redis 密码。
func RedisPassword() (string, error) {
	return credential("REDIS_PASSWORD")
}

// RedisAddress 区分容器内地址和本机发布端口。
func RedisAddress() string {
	if Docker() {
		return "redis:6379"
	}
	return "127.0.0.1:16379"
}
