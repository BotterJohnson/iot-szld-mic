package captcha

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

// 验证两倍图在给定位置有清晰的六个图标、三个提示和两支箭头。
func TestRenderPNG(t *testing.T) {
	centers := [6]Point{{169, 190}, {33, 91}, {287, 209}, {146, 108}, {66, 171}, {256, 104}}
	for _, icons := range [][6]int{{0, 1, 2, 3, 4, 5}, {9, 10, 11, 6, 7, 8}} {
		data, err := render(icons, centers)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if got := img.Bounds(); got != image.Rect(0, 0, 640, 480) {
			t.Fatalf("PNG 尺寸异常 %v", got)
		}
		for _, p := range centers {
			checkPaint(t, img, p, 22, 600)
		}
		for _, x := range []int32{88, 160, 232} {
			checkPaint(t, img, Point{x, 30}, 17, 300)
		}
		for _, x := range []int32{124, 196} {
			checkPaint(t, img, Point{x, 30}, 10, 60)
		}
	}
}

// 检查已知区域的可见笔画量，防止漏画或颜色与背景过于接近。
func checkPaint(t *testing.T, img image.Image, center Point, radius int32, minimum int) {
	t.Helper()
	count := 0
	for y := 2 * (center.Y - radius); y < 2*(center.Y+radius); y++ {
		for x := 2 * (center.X - radius); x < 2*(center.X+radius); x++ {
			r, _, _, _ := img.At(int(x), int(y)).RGBA()
			if r < 160*257 {
				count++
			}
		}
	}
	if count < minimum {
		t.Fatalf("中心 %v 附近可见笔画像素不足 %d", center, count)
	}
}
