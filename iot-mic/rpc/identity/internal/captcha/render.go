package captcha

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

const iconCount = 12

// render 在同一张两倍分辨率的位图上绘制提示和点选区，不向客户端输出图标编号或坐标。
func render(icons [6]int, centers [6]Point) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, 640, 480))
	band := image.NewUniform(color.RGBA{248, 251, 255, 255})
	draw.Draw(img, image.Rect(0, 0, 640, 118), band, image.Point{}, draw.Src)
	divider := image.NewUniform(color.RGBA{214, 227, 247, 255})
	draw.Draw(img, image.Rect(0, 118, 640, 120), divider, image.Point{}, draw.Src)
	// 柔和的渐变和点阵只做背景，保持所有候选图标的对比度一致。
	for y := 120; y < 480; y++ {
		shade := uint8((y - 120) / 24)
		bg := color.RGBA{240 - shade, 246 - shade/2, 255, 255}
		for x := 0; x < 640; x++ {
			if dx, dy := x%32-16, (y-120)%32-16; dx*dx+dy*dy <= 2 {
				img.SetRGBA(x, y, color.RGBA{203, 220, 247, 255})
			} else {
				img.SetRGBA(x, y, bg)
			}
		}
	}
	blue := image.NewUniform(color.RGBA{44, 93, 193, 255})
	arrow := image.NewUniform(color.RGBA{117, 147, 193, 255})
	for i, id := range icons {
		p := centers[i]
		iconMask(id, 2).paint(img, int(p.X), int(p.Y), blue)
		if i < 3 {
			iconMask(id, 1.5).paint(img, 88+i*72, 30, blue)
		}
	}
	a := brush{image.NewAlpha(image.Rect(-24, -24, 24, 24)), 1.4}
	a.line(-11, 0, 11, 0)
	a.line(3, -8, 11, 0, 3, 8)
	a.paint(img, 124, 30, arrow)
	a.paint(img, 196, 30, arrow)
	var data bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&data, img); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

// brush 用相对中心的局部坐标绘制圆头笔画，提示和候选共用同一套图形。
type brush struct {
	mask  *image.Alpha
	scale float64
}

// paint 将笔画遮罩中心与逻辑画布上的目标对齐。
func (b brush) paint(img *image.RGBA, x, y int, ink *image.Uniform) {
	bounds := b.mask.Bounds()
	draw.DrawMask(img, bounds.Add(image.Pt(2*x, 2*y)), ink, image.Point{}, b.mask, bounds.Min, draw.Over)
}

// dot 以像素中心到圆边界的距离估算覆盖率，笔画交叠处保留较大的覆盖率以免加粗。
func (b brush) dot(x, y, r float64) {
	x, y, r = x*b.scale, y*b.scale, r*b.scale
	for j := int(math.Floor(y - r - 1)); j <= int(math.Ceil(y+r)); j++ {
		for i := int(math.Floor(x - r - 1)); i <= int(math.Ceil(x+r)); i++ {
			dx, dy := float64(i)+0.5-x, float64(j)+0.5-y
			coverage := r + 0.5 - math.Sqrt(dx*dx+dy*dy)
			if coverage > 0 && coverage*255 > float64(b.mask.AlphaAt(i, j).A) {
				b.mask.SetAlpha(i, j, color.Alpha{uint8(min(1, coverage) * 255)})
			}
		}
	}
}

// line 沿相连的端点移动圆笔，采样间距控制在一个物理像素内。
func (b brush) line(x, y float64, points ...float64) {
	for len(points) >= 2 {
		dx, dy := points[0]-x, points[1]-y
		steps := math.Ceil(math.Hypot(dx, dy) * b.scale * 1.5)
		for i := 0.0; i <= steps; i++ {
			t := i / steps
			b.dot(x+dx*t, y+dy*t, 1.7)
		}
		x, y, points = points[0], points[1], points[2:]
	}
}

// arc 从正右方起按顺时针角度绘制圆弧。
func (b brush) arc(x, y, r, start, end float64) {
	steps := math.Ceil((end - start) * math.Pi / 180 * r * b.scale * 1.5)
	for i := 0.0; i <= steps; i++ {
		s, c := math.Sincos((start + (end-start)*i/steps) * math.Pi / 180)
		b.dot(x+r*c, y+r*s, 1.7)
	}
}

// iconMask 按图标编号绘制不同轮廓的手绘线稿，坐标单位为点选区的逻辑像素。
func iconMask(id int, scale float64) brush {
	b := brush{image.NewAlpha(image.Rect(-48, -48, 48, 48)), scale}
	switch id {
	case 0: // 小屋
		b.line(-19, -1, 0, -18, 19, -1)
		b.line(-14, -5, -14, 16, -5, 16, -5, 4, 5, 4, 5, 16, 14, 16, 14, -5)
	case 1: // 相机
		b.line(-19, -10, -9, -10, -6, -15, 6, -15, 9, -10, 19, -10, 19, 15, -19, 15, -19, -10)
		b.arc(0, 2, 7, 0, 360)
		b.dot(13, -5, 1.8)
	case 2: // 音符
		b.line(-7, 11, -7, -11, 15, -17, 15, 5)
		b.line(-7, -4, 15, -10)
		b.dot(-12, 11, 6.5)
		b.dot(10, 5, 6.5)
	case 3: // 咖啡杯
		b.line(-18, -4, 10, -4, 10, 7)
		b.arc(1, 7, 9, 0, 90)
		b.line(1, 16, -9, 16)
		b.arc(-9, 7, 9, 90, 180)
		b.line(-18, 7, -18, -4)
		b.arc(12, 2, 6, -90, 90)
		b.line(-9, -17, -9, -11)
		b.line(1, -17, 1, -11)
	case 4: // 太阳
		b.arc(0, 0, 9, 0, 360)
		for i := 0; i < 8; i++ {
			s, c := math.Sincos(float64(i) * math.Pi / 4)
			b.line(15*c, 15*s, 20*c, 20*s)
		}
	case 5: // 皇冠
		b.line(-19, -10, -9, -2, 0, -15, 9, -2, 19, -10, 14, 9, -14, 9, -19, -10)
		b.line(-13, 16, 13, 16)
	case 6: // 雨伞
		b.arc(0, 4, 18, 180, 360)
		b.line(-18, 4, 18, 4)
		b.line(0, -18, 0, -14)
		b.line(0, 4, 0, 13)
		b.arc(-5, 13, 5, 0, 180)
	case 7: // 信封
		b.line(-19, -13, 19, -13, 19, 13, -19, 13, -19, -13)
		b.line(-19, -12, 0, 3, 19, -12)
	case 8: // 船锚
		b.arc(0, -13, 5, 0, 360)
		b.line(0, -8, 0, 17)
		b.line(-8, -3, 8, -3)
		b.arc(0, 0, 17, 12, 168)
		b.line(-19, 11, -17, 3, -10, 7)
		b.line(19, 11, 17, 3, 10, 7)
	case 9: // 礼物
		b.line(-18, -6, 18, -6, 18, 2, -18, 2, -18, -6)
		b.line(-15, 2, -15, 17, 15, 17, 15, 2)
		b.line(0, -6, 0, 17)
		b.arc(-6, -12, 6, 90, 360)
		b.arc(6, -12, 6, 180, 450)
		b.line(0, -12, 0, -6)
	case 10: // 耳机
		b.arc(0, 0, 17, 180, 360)
		b.line(-17, 0, -17, 11, -14, 15, -9, 15, -9, 1, -17, 1)
		b.line(17, 0, 17, 11, 14, 15, 9, 15, 9, 1, 17, 1)
	case 11: // 时钟
		b.arc(0, 0, 18, 0, 360)
		b.line(0, -10, 0, 0, 8, 5)
	}
	return b
}
