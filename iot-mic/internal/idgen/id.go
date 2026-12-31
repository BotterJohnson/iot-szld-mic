// Package idgen 为本地单实例服务和初始化命令生成有符号 64 位雪花主键。
package idgen

import (
	"sync"
	"time"
)

// generator 的时间水位只在当前进程内有效，不能在多个进程间复用同一节点。
type generator struct {
	node     int64
	mu       sync.Mutex
	lastTick int64
}

// newGenerator 只在包初始化时绑定节点，配置越界或使用迁移专用节点时立即失败。
func newGenerator(node int64) *generator {
	if node < 0 || node >= 1023 {
		panic("无效或保留的雪花节点编号")
	}
	return &generator{node: node}
}

// next 使用当前 UTC 毫秒，所有调用共享本节点的时间和序号。
func (g *generator) next() int64 {
	return g.nextAt(time.Now().UnixMilli())
}

// nextAt 保留原有 41 位毫秒、10 位节点和 12 位序号布局。
// 回拨时沿用逻辑时间，序号用尽则自然进位到下一毫秒，不等待系统时钟追上。
func (g *generator) nextAt(millis int64) int64 {
	const epoch = 1577836800000 // 2020-01-01 UTC
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastTick = max((millis-epoch)<<12, g.lastTick+1)
	return g.lastTick>>12<<22 | g.node<<12 | g.lastTick&4095
}
