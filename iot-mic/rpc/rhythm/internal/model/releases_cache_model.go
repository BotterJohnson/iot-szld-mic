package model

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// releaseCatalogLimit 与草稿目录的 gRPC 消息上限一致，按最终序列化大小计算。
const releaseCatalogLimit = 4 << 20

// releaseKey 只按实际命中的版本编号分开存放冻结目录，客户端版本串不参与缓存键。
func releaseKey(id int64) string { return "rhythm:catalog:v1:" + strconv.FormatInt(id, 10) }

// SelectPublished 每次以当前数据库快照的已发布集合选版。停用和默认切换立即生效，缓存故障时回源。
func SelectPublished(ctx context.Context, tx *sql.Tx, cache *redis.Client, version string) (*pb.RhythmVersionDetail, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id,version,is_default FROM rhythm.release_version WHERE status='published'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var versions []releaseEntry
	for rows.Next() {
		var item releaseEntry
		if err = rows.Scan(&item.id, &item.version, &item.isDefault); err != nil {
			return nil, err
		}
		versions = append(versions, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	choice, err := selectEntry(versions, version)
	if err != nil {
		return nil, err
	}
	if detail := cachedRelease(ctx, cache, choice); detail != nil {
		return detail, nil
	}
	v, err := loadPublished(ctx, tx, choice.id)
	if err != nil {
		return nil, err
	}
	if cache != nil {
		if err = storeRelease(ctx, cache, v); err != nil {
			logx.WithContext(ctx).Error("律动目录缓存写入失败，返回数据库结果")
		}
	}
	return v, nil
}

// loadPublished 只向消费方返回已发布且完整的目录。英文缺失时回落中文，不改写编辑数据。
func loadPublished(ctx context.Context, tx *sql.Tx, id int64) (*pb.RhythmVersionDetail, error) {
	v, err := LoadRhythmDetail(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err = prepareReleaseCatalog(v, false); err != nil {
		return nil, err
	}
	return v, nil
}

// prepareReleaseCatalog 仅处理本次加载的内存副本。预检按默认版预留空间，防止后续切换默认时超限。
func prepareReleaseCatalog(v *pb.RhythmVersionDetail, publishing bool) error {
	if !releaseComplete(v) {
		return status.Error(codes.FailedPrecondition, "目录、模式、档位或分段不完整")
	}
	draft := v.Status == "draft"
	if publishing {
		v.Status = "published"
		v.IsDefault = true
		if v.PublishedAt == nil {
			v.PublishedAt = proto.Int64(time.Now().Unix())
		}
	} else if v.Status != "published" {
		return releaseConflict
	}
	for _, c := range v.Categories {
		if publishing && draft {
			c.Frozen = true
		}
		if !c.Frozen {
			return releaseConflict
		}
		if c.NameEn == "" {
			c.NameEn = c.Name
		}
		for _, m := range c.Modes {
			if m.NameEn == "" {
				m.NameEn = m.Name
			}
			for _, l := range m.Levels {
				if l.NameEn == "" {
					l.NameEn = l.Name
				}
			}
		}
	}
	if proto.Size(v) >= releaseCatalogLimit {
		return status.Error(codes.FailedPrecondition, "律动目录超过传输上限")
	}
	return nil
}

// cachedRelease 只接受同一实际主键、版本和状态的完整目录，损坏或切换前的内容按未命中处理。
func cachedRelease(ctx context.Context, cache *redis.Client, choice releaseEntry) *pb.RhythmVersionDetail {
	if cache == nil {
		return nil
	}
	child, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	raw, err := cache.Get(child, releaseKey(choice.id)).Bytes()
	if err != nil || len(raw) >= releaseCatalogLimit {
		return nil
	}
	v := &pb.RhythmVersionDetail{}
	if proto.Unmarshal(raw, v) != nil || v.Id != choice.id || v.Version != choice.version || v.IsDefault != choice.isDefault || prepareReleaseCatalog(v, false) != nil {
		return nil
	}
	return v
}

// storeRelease 写入限时缓存。选版查询允许降级，手动刷新必须报告真实失败。
func storeRelease(ctx context.Context, cache *redis.Client, v *pb.RhythmVersionDetail) error {
	if cache == nil {
		return status.Error(codes.Unavailable, "律动目录缓存不可用")
	}
	if err := prepareReleaseCatalog(v, false); err != nil {
		return err
	}
	raw, err := proto.Marshal(v)
	if err != nil || len(raw) >= releaseCatalogLimit {
		return status.Error(codes.FailedPrecondition, "律动目录超过传输上限")
	}
	child, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err = cache.Set(child, releaseKey(v.Id), raw, 30*time.Minute).Err(); err != nil {
		return status.Error(codes.Unavailable, "律动目录缓存刷新失败")
	}
	return nil
}

// RefreshPublished 跳过旧缓存，重新读取并覆盖指定已发布版本的目录。
func RefreshPublished(ctx context.Context, tx *sql.Tx, cache *redis.Client, id int64) (*pb.RhythmReleaseResult, error) {
	v, err := loadPublished(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err = storeRelease(ctx, cache, v); err != nil {
		return nil, err
	}
	return &pb.RhythmReleaseResult{Id: v.Id, Version: v.Version, Status: v.Status, IsDefault: v.IsDefault, ChangedFields: []string{"catalog_cache"}}, nil
}

// InvalidatePublished 仅在发布事务提交后失效目标及受影响版本，缓存异常不把成功写入改为可重试失败。
func InvalidatePublished(ctx context.Context, cache *redis.Client, result *pb.RhythmReleaseResult) {
	if cache == nil || result == nil || len(result.ChangedFields) == 0 {
		return
	}
	keys := []string{releaseKey(result.Id)}
	if result.PreviousDefaultId != nil {
		keys = append(keys, releaseKey(*result.PreviousDefaultId))
	}
	if result.DisabledId != nil && (result.PreviousDefaultId == nil || *result.PreviousDefaultId != *result.DisabledId) {
		keys = append(keys, releaseKey(*result.DisabledId))
	}
	child, cancel := context.WithTimeout(context.WithoutCancel(ctx), 100*time.Millisecond)
	defer cancel()
	if cache.Del(child, keys...).Err() != nil {
		logx.WithContext(ctx).Error("律动目录失效通知失败，后续选版仍按数据库复核")
	}
}
