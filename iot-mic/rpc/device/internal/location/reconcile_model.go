package location

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// pendingTask 仅携带回查历史结果所需的内部标识。
type pendingTask struct {
	id, deviceID int64
	requestID    string
}

// reconcilePending 先短暂占用最久未回查的任务，释放连接后只读回查，不重发、不再次占额。
func (s *Service) reconcilePending(ctx context.Context, before time.Time) error {
	rows, err := s.db.QueryContext(ctx, `WITH candidates AS (
        SELECT id FROM device.location_task WHERE status='running' AND started_at IS NOT NULL AND updated_at<=$1
        ORDER BY updated_at,id LIMIT 20 FOR UPDATE SKIP LOCKED
    )
    UPDATE device.location_task t SET updated_at=clock_timestamp()
    FROM candidates c WHERE t.id=c.id RETURNING t.id,t.device_id,t.request_id`, before)
	if err != nil {
		return err
	}
	defer rows.Close()
	var pending []pendingTask
	for rows.Next() {
		var task pendingTask
		if err = rows.Scan(&task.id, &task.deviceID, &task.requestID); err != nil {
			return err
		}
		pending = append(pending, task)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	for _, task := range pending {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fix, callErr := s.provider.Lookup(ctx, task.requestID)
		if callErr != nil && !errors.Is(callErr, errRejected) {
			continue
		}
		// 重复回查及迟到的原请求只允许首次确认结果生效。
		err = s.transaction(ctx, func(tx *sql.Tx) error {
			return finish(ctx, tx, task.id, task.deviceID, fix, callErr)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
