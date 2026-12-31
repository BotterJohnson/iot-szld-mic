package model

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReleaseStore 发布事务只访问律动库，外部引用由各归属服务按本次目录批量校验。
type ReleaseStore struct {
	Tx       *sql.Tx
	Validate func(context.Context, []int64, []string, []string) error
}

// releaseConflict 对外仅说明状态不允许变化，不透传数据库错误或目录内容。
var releaseConflict = status.Error(codes.FailedPrecondition, "律动版本当前状态不允许该操作")

// lock 先串行化发布操作，再锁版本行。首发尚无默认行时同样不能并发选出两个默认版。
func (s ReleaseStore) lock(ctx context.Context, id int64) (*pb.RhythmReleaseResult, error) {
	if _, err := s.Tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('rhythm.release_version.publish',0))"); err != nil {
		return nil, err
	}
	out := &pb.RhythmReleaseResult{Id: id}
	err := s.Tx.QueryRowContext(ctx, "SELECT version,status,is_default FROM rhythm.release_version WHERE id=$1 FOR UPDATE", id).Scan(&out.Version, &out.Status, &out.IsDefault)
	return out, err
}

// verify 锁定草稿引用的分类后重新读取，避免复核期间目录、档位或适配规则被并发替换。
func (s ReleaseStore) verify(ctx context.Context, id int64) error {
	if _, err := s.Tx.ExecContext(ctx, `SELECT c.id FROM rhythm.category c JOIN rhythm.release_category rc ON rc.category_id=c.id
   WHERE rc.release_id=$1 ORDER BY c.id FOR UPDATE OF c`, id); err != nil {
		return err
	}
	detail, err := LoadRhythmDetail(ctx, s.Tx, id)
	if err != nil {
		return err
	}
	if err = prepareReleaseCatalog(detail, true); err != nil {
		return err
	}
	models, caps, files := RhythmRefs(detail)
	if len(models)+len(caps)+len(files) == 0 {
		return nil
	}
	if s.Validate == nil {
		return status.Error(codes.Unavailable, "律动引用校验不可用")
	}
	return s.Validate(ctx, models, caps, files)
}

// releaseComplete 视图仅为从第一段连续编号的档位生成数据区，数据库触发器负责最终冻结。
func releaseComplete(v *pb.RhythmVersionDetail) bool {
	if len(v.GetCategories()) == 0 {
		return false
	}
	for _, c := range v.Categories {
		if len(c.GetModes()) == 0 {
			return false
		}
		for _, m := range c.Modes {
			if len(m.GetLevels()) == 0 {
				return false
			}
			for _, l := range m.Levels {
				if l.GetPayloadHex() == "" || l.TotalMinutes <= 0 || len(l.Segments) == 0 {
					return false
				}
			}
		}
	}
	return true
}

// Publish 发布草稿或重新启用历史版本。仅当还没有默认版时自动设为默认版。
func (s ReleaseStore) Publish(ctx context.Context, id int64) (*pb.RhythmReleaseResult, error) {
	target, err := s.lock(ctx, id)
	if err != nil {
		return nil, err
	}
	if target.Status == "published" {
		return nil, releaseConflict
	}
	return s.activate(ctx, target, false, nil)
}

// Disable 禁止直接停用默认版，须先选择新默认版或通过回退原子切换。
func (s ReleaseStore) Disable(ctx context.Context, id int64) (*pb.RhythmReleaseResult, error) {
	target, err := s.lock(ctx, id)
	if err != nil {
		return nil, err
	}
	if target.IsDefault || target.Status != "published" {
		return nil, releaseConflict
	}
	if _, err = s.Tx.ExecContext(ctx, "UPDATE rhythm.release_version SET status='disabled' WHERE id=$1", id); err != nil {
		return nil, err
	}
	target.Status = "disabled"
	target.ChangedFields = []string{"status"}
	return target, nil
}

// SetDefault 只切换当前已发布版本的默认标志，不停用其他版本。
func (s ReleaseStore) SetDefault(ctx context.Context, id int64) (*pb.RhythmReleaseResult, error) {
	target, err := s.lock(ctx, id)
	if err != nil {
		return nil, err
	}
	if target.Status != "published" {
		return nil, releaseConflict
	}
	if target.IsDefault {
		return target, nil
	}
	return s.activate(ctx, target, true, nil)
}

// Rollback 历史版本可从停用状态恢复并成为默认版。指定问题版本时同事务撤下，避免显式选版再次命中。
func (s ReleaseStore) Rollback(ctx context.Context, id int64, disableID *int64) (*pb.RhythmReleaseResult, error) {
	if disableID != nil && *disableID == id {
		return nil, status.Error(codes.InvalidArgument, "不能停用回退目标")
	}
	target, err := s.lock(ctx, id)
	if err != nil {
		return nil, err
	}
	if target.Status == "draft" {
		return nil, releaseConflict
	}
	if disableID != nil {
		var state string
		if err = s.Tx.QueryRowContext(ctx, "SELECT status FROM rhythm.release_version WHERE id=$1 FOR UPDATE", *disableID).Scan(&state); err != nil {
			return nil, err
		}
		if state != "published" {
			return nil, releaseConflict
		}
	}
	return s.activate(ctx, target, true, disableID)
}

// activate 在外部引用复核成功后，先撤旧默认再设新默认，全部变化与内容冻结一并提交。
func (s ReleaseStore) activate(ctx context.Context, target *pb.RhythmReleaseResult, makeDefault bool, disableID *int64) (*pb.RhythmReleaseResult, error) {
	if err := s.verify(ctx, target.Id); err != nil {
		return nil, err
	}
	var prior int64
	err := s.Tx.QueryRowContext(ctx, "SELECT id FROM rhythm.release_version WHERE is_default FOR UPDATE").Scan(&prior)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		makeDefault = true
	case err != nil:
		return nil, err
	case makeDefault && prior != target.Id:
		if _, err = s.Tx.ExecContext(ctx, "UPDATE rhythm.release_version SET is_default=false WHERE id=$1", prior); err != nil {
			return nil, err
		}
		target.PreviousDefaultId = &prior
	}
	if target.Status != "published" {
		target.ChangedFields = append(target.ChangedFields, "status")
	}
	if target.IsDefault != makeDefault {
		target.ChangedFields = append(target.ChangedFields, "is_default")
	}
	if len(target.ChangedFields) > 0 {
		if _, err = s.Tx.ExecContext(ctx, "UPDATE rhythm.release_version SET status='published',is_default=$2 WHERE id=$1", target.Id, makeDefault); err != nil {
			return nil, err
		}
		target.Status = "published"
		target.IsDefault = makeDefault
	}
	if disableID != nil {
		if _, err = s.Tx.ExecContext(ctx, "UPDATE rhythm.release_version SET status='disabled' WHERE id=$1", *disableID); err != nil {
			return nil, err
		}
		target.DisabledId = disableID
		target.ChangedFields = append(target.ChangedFields, "disabled_id")
	}
	return target, nil
}
