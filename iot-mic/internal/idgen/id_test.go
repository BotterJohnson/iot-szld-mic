package idgen

import (
	"sync"
	"testing"
)

// TestNodeAssignments 各入口每次都复用已分配的独立节点，连续超过单毫秒容量仍递增。
func TestNodeAssignments(t *testing.T) {
	// 表中保留独立的预期节点值，防止两个入口意外共用一个编号。
	for _, tc := range []struct {
		node int64
		next func() int64
	}{
		{1, InitAdmin},
		{2, Platform},
		{3, Identity},
		{4, InitAccess},
		{5, Device},
		{6, Rhythm},
	} {
		var previous int64
		for range 5000 {
			id := tc.next()
			if id <= previous || (id>>12)&1023 != tc.node {
				t.Fatalf("节点 %d 发号重复、倒序或节点位不符", tc.node)
			}
			previous = id
		}
	}
}

// TestClockRollbackAndOverflow 固定时间验证原纪元、位布局、回拨与序号溢出，不依赖真实等待。
func TestClockRollbackAndOverflow(t *testing.T) {
	const now int64 = 1577836800017
	for _, node := range []int64{0, 1022} {
		gen := newGenerator(node)
		want := int64(17<<22) | node<<12
		if gen.nextAt(now) != want || gen.nextAt(now-5) != want+1 {
			t.Fatalf("节点 %d 时间位或回拨处理错误", node)
		}
		for seq := int64(2); seq < 4096; seq++ {
			if gen.nextAt(now) != want+seq {
				t.Fatalf("节点 %d 毫秒内序号 %d 错误", node, seq)
			}
		}
		if gen.nextAt(now) != want+1<<22 || gen.nextAt(now+2) != want+2<<22 {
			t.Fatalf("节点 %d 未正确推进逻辑毫秒或恢复真实时间", node)
		}
	}
}

// TestReservedNodes 验证无效节点和迁移专用节点在初始化时即被拒绝。
func TestReservedNodes(t *testing.T) {
	for _, node := range []int64{-1, 1023, 1024} {
		// 每个非法节点单独捕获启动失败。
		func() {
			// 未触发异常说明配置错误会进入业务发号。
			defer func() {
				if recover() == nil {
					t.Errorf("非法节点 %d 被接纳", node)
				}
			}()
			newGenerator(node)
		}()
	}
}

// TestConcurrentIDs 同一节点并发发号，固定同一毫秒迫使逻辑时钟跨越序号上限。
func TestConcurrentIDs(t *testing.T) {
	const workers, batch = 8, 1200
	gen := newGenerator(3)
	var ids [workers][batch]int64
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		// 每个并发调用只写自己的结果，汇总后统一检查唯一性。
		go func() {
			defer wg.Done()
			for j := range ids[i] {
				ids[i][j] = gen.nextAt(1577836800017)
			}
		}()
	}
	wg.Wait()
	seen := make(map[int64]bool, workers*batch)
	for i := range ids {
		var previous int64
		for _, id := range ids[i] {
			if id <= previous || (id>>12)&1023 != 3 || seen[id] {
				t.Fatal("并发发号重复、倒序或节点位串用")
			}
			previous = id
			seen[id] = true
		}
	}
}
