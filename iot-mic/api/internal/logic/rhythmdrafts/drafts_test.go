package rhythmdrafts

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// TestDraftMedia 旧分类及模式的临时地址或内部对象键不得暴露给管理端，也不得修改发布校验读取的原始引用。
func TestDraftMedia(t *testing.T) {
	mode := &rhythm.RhythmModeView{Icon: "0", Background: "private/SECRET.png"}
	cat := &rhythm.RhythmCategoryView{Icon: "https://example.invalid/icon?token=SECRET", Modes: []*rhythm.RhythmModeView{mode}}
	value := &rhythm.RhythmVersionDetail{Categories: []*rhythm.RhythmCategoryView{cat, {Icon: "-3"}}}
	out, err := VersionDetail(value)
	if err != nil || out.Categories[0].Icon != "" || out.Categories[0].Modes[0].Background != "" || out.Categories[0].Modes[0].Icon != "0" || out.Categories[1].Icon != "-3" {
		t.Fatal("目录媒体只能返回十进制文件主键")
	}
	if mode.Background == "" || cat.Icon == "" {
		t.Fatal("不能改写内部目录引用")
	}
}
