package model

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SelectForDispatch 与发布操作使用同一把事务锁，多个设备可同时下发，切换版本须排在本批分派之后。
// 读已提交保证等待写锁后重新选版。下发不信任缓存中的目录或协议数据。
func SelectForDispatch(ctx context.Context, tx *sql.Tx, requested string, expected int64) (*pb.RhythmVersionDetail, error) {
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock_shared(hashtextextended('rhythm.release_version.publish',0))"); err != nil {
		return nil, err
	}
	v, err := SelectPublished(ctx, tx, nil, requested)
	if err != nil {
		return nil, err
	}
	if v.Id != expected {
		return nil, status.Error(codes.FailedPrecondition, "已发布版本发生变化，请重新获取目录")
	}
	return v, nil
}
