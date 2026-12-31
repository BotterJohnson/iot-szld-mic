package localdev

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// AvatarPublicURL 只从部署配置取得头像网关源地址，不使用请求头或存储服务地址。
func AvatarPublicURL() (*url.URL, error) {
	raw := os.Getenv("IOT_AVATAR_PUBLIC_URL")
	if raw == "" {
		raw = "http://127.0.0.1:18080"
	}
	u, err := parseOrigin(raw)
	if err != nil || strings.TrimSuffix(u.Hostname(), ".") == "seaweedfs" {
		return nil, errors.New("头像公开地址配置无效")
	}
	return u, nil
}

// parseOrigin 统一规范化主机和端口，拒绝凭据、业务路径、查询和片段，避免回显原配置。
func parseOrigin(raw string) (*url.URL, error) {
	invalid := errors.New("服务源地址配置无效")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		u.Hostname() == "" || strings.HasSuffix(u.Host, ":") || strings.ContainsAny(raw, "?#") ||
		(u.EscapedPath() != "" && u.EscapedPath() != "/") {
		return nil, invalid
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return nil, invalid
		}
		port = strconv.FormatUint(n, 10)
		if (u.Scheme == "https" && n == 443) || (u.Scheme == "http" && n == 80) {
			port = ""
		}
	}
	if port != "" {
		host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return &url.URL{Scheme: u.Scheme, Host: host}, nil
}
