package svc

import (
	"context"
	"database/sql"
)

// WithTx 读操作使用一致快照，写入由业务在事务内按需锁定目标。注入的外部事务由调用者控制提交和回滚。
func WithTx(ctx context.Context, s *ServiceContext, readOnly bool, fn func(*sql.Tx) error) error {
	if s == nil {
		return sql.ErrConnDone
	}
	if tx, ok := s.DB.(*sql.Tx); ok && tx != nil {
		return fn(tx)
	}
	db, ok := s.DB.(*sql.DB)
	if !ok || db == nil {
		return sql.ErrConnDone
	}
	opts := &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	if readOnly {
		opts = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
	}
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
