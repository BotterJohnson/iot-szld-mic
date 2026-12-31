package logic

import (
	"slices"
	"testing"
)

// TestAdminDelta 关系差异按 ID 集合计算，允许零值与负值，输入顺序不影响结果。
func TestAdminDelta(t *testing.T) {
	add, remove := adminDelta([]int64{8, 7, 0, 8}, []int64{-2, 0, 3, -2})
	if !slices.Equal(add, []int64{-2, 3}) || !slices.Equal(remove, []int64{7, 8}) {
		t.Fatal("关系差异与实际变更不一致")
	}
}
