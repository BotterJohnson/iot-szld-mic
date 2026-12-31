package captcha

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"

	"github.com/redis/go-redis/v9"
)

// pickSix 从候选列表中无放回地随机抽取六项，位置和图标各抽一次。
func pickSix(size int) ([6]int, error) {
	pool := make([]int, size)
	for i := range pool {
		pool[i] = i
	}
	var picked [6]int
	for i := range picked {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(size-i)))
		if err != nil {
			return picked, err
		}
		j := int(n.Int64())
		picked[i], pool[j] = pool[j], pool[size-i-1]
	}
	return picked, nil
}

// picture 每个分区容纳一个图标，保留足够间距使各自 24 像素的点击半径互不相交。
func picture() ([]byte, []Point, error) {
	icons, err := pickSix(iconCount)
	if err != nil {
		return nil, nil, err
	}
	slots, err := pickSix(6)
	if err != nil {
		return nil, nil, err
	}
	var jitter [12]byte
	rand.Read(jitter[:])
	var centers [6]Point
	for i, slot := range slots {
		centers[i] = Point{
			X: int32(38 + slot%3*106 + int(jitter[2*i])%33),
			Y: int32(93 + slot/3*90 + int(jitter[2*i+1])%25),
		}
	}
	image, err := render(icons, centers)
	return image, centers[:3], err
}

// 旧图过期或已消费时仍可刷新。存在的旧图仅允许同来源、同用途原子替换。
// 用 Redis 实际过期时间作为倒计时依据，避免与应用时钟偏差。
var issue = redis.NewScript(`
if KEYS[2] then
    local old = redis.call("GET", KEYS[2])
    if old and cjson.decode(old).Binding ~= ARGV[2] then return 0 end
end
redis.call("SET", KEYS[1], ARGV[1], "EX", 120)
if KEYS[2] then redis.call("DEL", KEYS[2]) end
return redis.call("EXPIRETIME", KEYS[1])
`)

// Create 按来源限制取图次数后生成随机图像，返回短时挑战。
func Create(ctx context.Context, client redis.UniversalClient, purpose, source, previousID string) (Challenge, error) {
	digest, err := reserve(ctx, client, "create", source)
	if err != nil {
		return Challenge{}, err
	}
	if purpose != "login" && purpose != "register" || previousID != "" && !idPattern.MatchString(previousID) {
		return Challenge{}, ErrInvalid
	}
	image, points, err := picture()
	if err != nil {
		return Challenge{}, err
	}
	binding := purpose + ":" + digest
	data, err := json.Marshal(solution{Binding: binding, Points: points})
	if err != nil {
		return Challenge{}, err
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	id := hex.EncodeToString(nonce[:])
	keys := []string{challengePrefix + id}
	if previousID != "" {
		keys = append(keys, challengePrefix+previousID)
	}
	expires, err := issue.Run(ctx, client, keys, data, binding).Int64()
	if err != nil {
		return Challenge{}, err
	}
	if expires == 0 {
		return Challenge{}, ErrInvalid
	}
	return Challenge{ID: id, Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(image), ExpiresAt: expires}, nil
}
