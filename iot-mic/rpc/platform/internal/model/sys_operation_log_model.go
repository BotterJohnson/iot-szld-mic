package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysOperationLogModel = (*customSysOperationLogModel)(nil)

type (
	// SysOperationLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysOperationLogModel.
	SysOperationLogModel interface {
		sysOperationLogModel
		withSession(session sqlx.Session) SysOperationLogModel
	}

	customSysOperationLogModel struct {
		*defaultSysOperationLogModel
	}
)

// NewSysOperationLogModel returns a model for the database table.
func NewSysOperationLogModel(conn sqlx.SqlConn) SysOperationLogModel {
	return &customSysOperationLogModel{
		defaultSysOperationLogModel: newSysOperationLogModel(conn),
	}
}

func (m *customSysOperationLogModel) withSession(session sqlx.Session) SysOperationLogModel {
	return NewSysOperationLogModel(sqlx.NewSqlConnFromSession(session))
}
