package model

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// releaseSizeSample 用合成名称精确控制协议消息体大小，测试不依赖业务库或外部缓存。
func releaseSizeSample(name string) *pb.RhythmVersionDetail {
	level := &pb.RhythmLevelView{Name: name, TotalMinutes: 1, PayloadHex: "0101012801", Segments: []*pb.RhythmSegment{{Position: 1, RateTenths: 40, DurationMinutes: 1}}}
	mode := &pb.RhythmModeView{Name: "模式", Levels: []*pb.RhythmLevelView{level}}
	cat := &pb.RhythmCategoryView{Name: "分类", Frozen: true, Modes: []*pb.RhythmModeView{mode}}
	return &pb.RhythmVersionDetail{Id: 5, Version: "1.0", Status: "published", Categories: []*pb.RhythmCategoryView{cat}}
}

// TestReleaseCacheSize 旧缓存即使本身小于上限，也不能在补全英文名称后返回超限目录。
func TestReleaseCacheSize(t *testing.T) {
	server := miniredis.RunT(t)
	cache := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	defer cache.Close()
	ctx := t.Context()
	v := releaseSizeSample(strings.Repeat("a", 2<<20))
	raw, err := proto.Marshal(v)
	if err != nil || len(raw) >= 4<<20 {
		t.Fatal("样本必须在英文名称回落前小于上限")
	}
	if server.Set(releaseKey(v.Id), string(raw)) != nil {
		t.Fatal("无法写入历史缓存样本")
	}
	choice := releaseEntry{id: v.Id, version: v.Version}
	if cachedRelease(ctx, cache, choice) != nil {
		t.Fatal("超限旧缓存必须视为未命中")
	}
	if err = storeRelease(ctx, cache, v); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("超限目录不应写入缓存")
	}
	v = releaseSizeSample("档位")
	if err = storeRelease(ctx, cache, v); err != nil {
		t.Fatal("合法目录写入失败")
	}
	got := cachedRelease(ctx, cache, choice)
	if got == nil || got.Categories[0].Modes[0].Levels[0].NameEn != "档位" {
		t.Fatal("缓存与数据库读取的展示名称不一致")
	}
}

// TestReleasePublishSize 发布前算入新增的冻结标志、发布信息和回落名称，已发布目录也须再次核对。
func TestReleasePublishSize(t *testing.T) {
	for _, draft := range []bool{true, false} {
		v := releaseSizeSample(strings.Repeat("a", 2<<20))
		if draft {
			v.Status = "draft"
			v.Categories[0].Frozen = false
		}
		if proto.Size(v) >= 4<<20 || status.Code(prepareReleaseCatalog(v, draft)) != codes.FailedPrecondition {
			t.Fatal("回落后超限的目录不得发布或读取")
		}
	}
	v := releaseSizeSample("档位")
	v.Status = "draft"
	v.Categories[0].Frozen = false
	v.Categories[0].NameEn = "Category"
	if err := prepareReleaseCatalog(v, true); err != nil || v.Categories[0].NameEn != "Category" || !v.Categories[0].Frozen || v.PublishedAt == nil || !v.IsDefault || v.Status != "published" {
		t.Fatal("预估结果应保留英文名称并包含完整发布信息")
	}
	// 在有效目录中填满剩余字节，校验与草稿和缓存使用完全相同的边界。
	v.Name = strings.Repeat("b", 4<<20)
	v.Name = v.Name[:len(v.Name)-(proto.Size(v)-(4<<20))]
	if proto.Size(v) != 4<<20 || status.Code(prepareReleaseCatalog(v, false)) != codes.FailedPrecondition {
		t.Fatal("达到上限的发布目录必须拒绝")
	}
	v.Name = v.Name[:len(v.Name)-1]
	if err := prepareReleaseCatalog(v, false); err != nil {
		t.Fatal("小于上限的目录应能正常传输")
	}
}
