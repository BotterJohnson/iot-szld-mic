package svc

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestAvatarFilerNoS3Credentials 验证仅配置原私有桶和内网 Filer 即可初始化，无需 S3 密钥。
func TestAvatarFilerNoS3Credentials(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "1")
	t.Setenv("IOT_FILER_URL", "")
	t.Setenv("S3_BUCKET", "avatar-test")
	t.Setenv("S3_ACCESS_KEY", "")
	t.Setenv("S3_SECRET_KEY", "")
	bucket, err := newAvatarBucket()
	if err != nil || bucket == nil || bucket.Name() != "avatar-test" {
		t.Fatal("未使用原桶名或仍依赖 S3 凭据")
	}
	t.Setenv("IOT_FILER_URL", "http://nonprivate.example.test")
	if b, err := newAvatarBucket(); b != nil || err == nil {
		t.Fatal("无可用私有 Filer 地址时应停用头像存储")
	}
}

// filerTransport 离线检查 Filer 请求，不启动服务或访问真实存储。
type filerTransport func(*http.Request) (*http.Response, error)

// TestDeviceFilerBoundary 使用实际生成的随机键核对设备文件与头像两个目录互斥。
func TestDeviceFilerBoundary(t *testing.T) {
	calls := 0
	// 只允许已校验的两个设备文件路径进入离线传输层。
	transport := filerTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if !strings.HasPrefix(r.URL.Path, "/buckets/test/device-files/") {
			t.Fatal("目录错误")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("abc"))}, nil
	})
	avatar := avatarBucket{client: &http.Client{Transport: transport}, root: "http://test.invalid/buckets/test/"}
	files := avatar
	files.deviceFiles = true
	for _, purpose := range []string{"fault", "firmware"} {
		key := "device-files/" + purpose + "/71/" + rand.Text()
		if err := files.Put(t.Context(), key, "application/octet-stream", []byte("abc")); err != nil {
			t.Fatal("合法设备文件遭拒", err)
		}
		if _, err := avatar.Open(t.Context(), key); err == nil {
			t.Fatal("头像入口读到了设备文件")
		}
	}
	if _, err := files.Open(t.Context(), "avatars/web/71/"+rand.Text()); err == nil || calls != 2 {
		t.Fatal("两个私有目录未隔离")
	}
}

// RoundTrip 将构造好的请求交给测试场景处理。
func (f filerTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestAvatarFiler 检查兼容旧桶路径、原始图片和私有边界，失败时不得携带对象或底层错误。
func TestAvatarFiler(t *testing.T) {
	t.Setenv("IOT_DOCKER_DEV", "1")
	t.Setenv("IOT_FILER_URL", "")
	t.Setenv("S3_BUCKET", "avatar-test")
	store, err := newAvatarBucket()
	if err != nil {
		t.Fatal("头像存储初始化失败")
	}
	client := store.(*avatarBucket).client
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil || !transport.DisableCompression || client.Timeout <= 0 {
		t.Fatal("Filer 应直连并限制超时，保留原始字节")
	}
	const key = "avatars/web/-42/abcdef1234567890abcdef1234567890"
	payload := []byte("synthetic image")
	calls, code := 0, http.StatusCreated
	// 记录精确请求，模拟上传、下载、重定向及底层错误。
	client.Transport = filerTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != "http://seaweedfs:8888/buckets/avatar-test/"+key || r.Header.Get("Authorization") != "" {
			t.Fatal("Filer 必须直接使用旧私有桶与原键，不应携带签名或凭据")
		}
		if r.Method == http.MethodPut {
			defer r.Body.Close()
			got, err := io.ReadAll(r.Body)
			if err != nil || !bytes.Equal(got, payload) || r.ContentLength != int64(len(payload)) || r.Header.Get("Content-Type") != "image/png" {
				t.Fatal("上传必须为原始 MIME 和字节")
			}
		} else if r.Method != http.MethodGet {
			t.Fatal("下载应使用 GET")
		}
		if code == 0 {
			return nil, errors.New("SECRET_TRANSPORT")
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Location": {"https://other.example.test/SECRET_REDIRECT"}}, Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})
	if err := store.Put(t.Context(), key, "image/png", payload); err != nil || calls != 1 {
		t.Fatal("应单次写入头像")
	}
	code = http.StatusOK
	obj, err := store.Open(t.Context(), key)
	if err != nil || calls != 2 {
		t.Fatal("应单次读取头像")
	}
	got, err := io.ReadAll(obj)
	if obj.Close() != nil || err != nil || !bytes.Equal(got, payload) {
		t.Fatal("下载内容错误")
	}
	for _, invalid := range []string{"other/file", "../outside", key + "?download", key + "%2f"} {
		if obj, err := store.Open(t.Context(), invalid); err == nil || obj != nil || calls != 2 {
			t.Fatal("非头像路径不得发往 Filer")
		}
	}
	for _, code = range []int{http.StatusTemporaryRedirect, http.StatusNotFound, http.StatusInternalServerError, 0} {
		before := calls
		putErr := store.Put(t.Context(), key, "image/png", payload)
		obj, getErr := store.Open(t.Context(), key)
		if obj != nil || calls != before+2 {
			t.Fatal("不应跟随重定向或返回错误响应体")
		}
		for _, err := range []error{putErr, getErr} {
			if err == nil || strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "SECRET_") {
				t.Fatal("底层错误必须屏蔽敏感信息")
			}
		}
	}
}

// TestPrivateFilerBoundary 通用私有文件须遵循独立目录、文件编号与随机名格式，头像仍不能读取。
func TestPrivateFilerBoundary(t *testing.T) {
	calls := 0
	// 只有合法的独立私有目录能够到达受控的存储传输层。
	transport := filerTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if !strings.HasPrefix(r.URL.Path, "/buckets/test/platform-files/private/") {
			t.Fatal("通用私有文件路径错误")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("abc"))}, nil
	})
	avatar := avatarBucket{client: &http.Client{Transport: transport}, root: "http://test.invalid/buckets/test/"}
	files := avatar
	files.deviceFiles = true
	key := "platform-files/private/71/" + rand.Text()
	if err := files.Put(t.Context(), key, "application/octet-stream", []byte("abc")); err != nil {
		t.Fatal("私有文件未写入")
	}
	if _, err := avatar.Open(t.Context(), key); err == nil {
		t.Fatal("头像读取了通用私有文件")
	}
	for _, bad := range []string{"platform-files/private/71/../" + rand.Text(), "platform-files/private/71/x", "platform-files/private/x/" + rand.Text(), "platform-files/avatar/71/" + rand.Text()} {
		if _, err := files.Open(t.Context(), bad); err == nil {
			t.Fatal("无效路径不应向存储发请求")
		}
	}
	if calls != 1 {
		t.Fatal("文件目录隔离失效")
	}
}
