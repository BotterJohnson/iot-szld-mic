package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysJobLogModel = (*customSysJobLogModel)(nil)

type (
	// SysJobLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysJobLogModel.
	SysJobLogModel interface {
		sysJobLogModel
		withSession(session sqlx.Session) SysJobLogModel
	}

	customSysJobLogModel struct {
		*defaultSysJobLogModel
	}
)

// NewSysJobLogModel returns a model for the database table.
func NewSysJobLogModel(conn sqlx.SqlConn) SysJobLogModel {
	return &customSysJobLogModel{
		defaultSysJobLogModel: newSysJobLogModel(conn),
	}
}

func (m *customSysJobLogModel) withSession(session sqlx.Session) SysJobLogModel {
	return NewSysJobLogModel(sqlx.NewSqlConnFromSession(session))
}
