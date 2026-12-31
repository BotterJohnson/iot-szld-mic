package svc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

// AvatarBucket 将头像读写限定在配置好的单个私有桶内。
type AvatarBucket interface {
	// Name 返回登记元数据所需的桶标识。
	Name() string
	// Put 按原始字节上传已校验的图片。
	Put(ctx context.Context, key, mediaType string, content []byte) error
	// Open 返回由调用方负责限量读取和释放的对象流。
	Open(ctx context.Context, key string) (io.ReadCloser, error)
}

// avatarBucket 通过内网 Filer 访问原有私有桶的头像目录。
type avatarBucket struct {
	client      *http.Client
	root        string
	name        string
	deviceFiles bool
}

// 专用文件与平台私有文件按固定前缀隔离，均不得通过头像入口访问。
var deviceKey = regexp.MustCompile("^(device-files/(fault|firmware|rhythm)|platform-files/private)/[1-9][0-9]*/[a-zA-Z0-9]{26}$")

// newAvatarBucket 只接受已校验的内网地址和单段桶名，不使用系统代理。
func newAvatarBucket() (AvatarBucket, error) {
	name, err := localdev.AvatarBucketName()
	origin := localdev.FilerAddress()
	if err != nil || origin == "" {
		return nil, errors.New("头像存储配置无效")
	}
	client := &http.Client{
		Transport: &http.Transport{DisableCompression: true},
		Timeout:   10 * time.Second,
		// 拒绝重定向，防止私有路径或上传正文被转发至其他地址。
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &avatarBucket{client: client, root: origin + "/buckets/" + name + "/", name: name}, nil
}

// Name 返回当前存储桶名，供元数据写入及查询使用。
func (b *avatarBucket) Name() string { return b.name }

// Put 头像文件较小，直接写入原始字节，业务层随后回读验证。
func (b *avatarBucket) Put(ctx context.Context, key, mediaType string, content []byte) error {
	body, err := b.request(ctx, http.MethodPut, key, mediaType, content)
	if err != nil {
		return err
	}
	defer body.Close()
	// 消费 Filer 的小型上传回执以复用连接，不解析或记录其中的文件信息。
	_, err = io.Copy(io.Discard, io.LimitReader(body, 4096))
	if err != nil {
		return errors.New("头像上传回执读取失败")
	}
	return nil
}

// Open 获取私有对象，下载过程中的错误仍由读取方检查。
func (b *avatarBucket) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return b.request(ctx, http.MethodGet, key, "", nil)
}

// request 按用途限定键格式，拒绝任意路径，屏蔽含对象键的底层错误和响应正文。
func (b *avatarBucket) request(ctx context.Context, method, key, mediaType string, content []byte) (io.ReadCloser, error) {
	parts := strings.SplitN(key, "/", 4)
	if len(parts) != 4 {
		return nil, errors.New("头像路径无效")
	}
	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || (b.deviceFiles && !deviceKey.MatchString(key)) || (!b.deviceFiles && !avatarkey.Valid(parts[1], id, key)) {
		return nil, errors.New("私有文件路径无效")
	}
	req, err := http.NewRequestWithContext(ctx, method, b.root+key, bytes.NewReader(content))
	if err != nil {
		return nil, errors.New("头像存储请求无效")
	}
	if method == http.MethodPut {
		req.Header.Set("Content-Type", mediaType)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, errors.New("头像存储请求失败")
	}
	if resp.StatusCode == http.StatusOK || (method == http.MethodPut &&
		(resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusNoContent)) {
		return resp.Body, nil
	}
	resp.Body.Close()
	return nil, errors.New("头像存储响应异常")
}
