// Package captcha 为管理端登录和注册生成并校验一次性顺序点选图。
package captcha

import "errors"

var (
	ErrInvalid = errors.New("验证码错误或已失效")
	ErrLimited = errors.New("验证码请求过于频繁")
)

// Point 使用完整 320×240 逻辑画布左上角为原点。
type Point struct{ X, Y int32 }

// Challenge 只向客户端提供短时标识、PNG 数据地址及 Unix 秒到期时间。
type Challenge struct {
	ID        string
	Image     string
	ExpiresAt int64
}
