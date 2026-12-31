package captcha

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/netip"
	"regexp"

	"github.com/redis/go-redis/v9"
)

const challengePrefix = "identity:captcha:challenge:"

var idPattern = regexp.MustCompile("^[0-9a-f]{32}$")

// solution 仅在 Redis 短时保留用途、来源摘要和顺序目标，不进入接口返回或日志。
type solution struct {
	Binding string
	Points  []Point
}

// 首次访问开启固定窗口，超额请求不延长窗口。
var allowance = redis.NewScript(`
local n = redis.call("INCR", KEYS[1])
if n == 1 then redis.call("EXPIRE", KEYS[1], 60) end
return n
`)

// reserve 取图和提交分开计数，登录与注册共享相同来源的额度。
func reserve(ctx context.Context, client redis.UniversalClient, action, source string) (string, error) {
	addr, err := netip.ParseAddr(source)
	if err != nil || addr.Zone() != "" {
		return "", ErrInvalid
	}
	digest := sha256.Sum256(addr.Unmap().AsSlice())
	key := hex.EncodeToString(digest[:])
	count, err := allowance.Run(ctx, client, []string{"identity:captcha:" + action + ":" + key}).Int64()
	if err != nil {
		return "", err
	}
	if count > 30 {
		return "", ErrLimited
	}
	return key, nil
}

// Verify 先按可信来源计次，再原子取出并删除挑战，错误点选也不可重试。
func Verify(ctx context.Context, client redis.UniversalClient, purpose, source, id string, points []Point) error {
	digest, err := reserve(ctx, client, "verify", source)
	if err != nil {
		return err
	}
	if !idPattern.MatchString(id) {
		return ErrInvalid
	}
	raw, err := client.GetDel(ctx, challengePrefix+id).Bytes()
	if errors.Is(err, redis.Nil) {
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	var want solution
	if err := json.Unmarshal(raw, &want); err != nil {
		return err
	}
	if want.Binding != purpose+":"+digest || len(points) != 3 || len(want.Points) != 3 {
		return ErrInvalid
	}
	for i, p := range points {
		// 校验画布边界后再计算半径，避免超大坐标平方回绕成有效距离。
		if p.X < 0 || p.X >= 320 || p.Y < 60 || p.Y >= 240 {
			return ErrInvalid
		}
		dx, dy := p.X-want.Points[i].X, p.Y-want.Points[i].Y
		if dx*dx+dy*dy > 24*24 {
			return ErrInvalid
		}
	}
	return nil
}
