package localdev

import (
	"errors"
	"net"
	"os"
	"regexp"
)

// FilerAddress 只允许 Compose 内部服务、回环和私有 IP。宿主未配置或地址无效时仅停用头像存储。
func FilerAddress() string {
	raw := os.Getenv("IOT_FILER_URL")
	if raw == "" && Docker() {
		return "http://seaweedfs:8888"
	}
	u, err := parseOrigin(raw)
	if err != nil {
		return ""
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if (Docker() && host == "seaweedfs") || host == "localhost" || ip.IsLoopback() || ip.IsPrivate() {
		return u.String()
	}
	return ""
}

var bucketName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// AvatarBucketName 沿用原桶名定位 /buckets 下的历史对象，限制为单个路径段。
func AvatarBucketName() (string, error) {
	name, err := credential("S3_BUCKET")
	if err != nil {
		return "", err
	}
	if !bucketName.MatchString(name) {
		return "", errors.New("头像存储桶名无效")
	}
	return name, nil
}
