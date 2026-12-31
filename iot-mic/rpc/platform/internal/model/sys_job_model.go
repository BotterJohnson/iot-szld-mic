package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysJobModel = (*customSysJobModel)(nil)

type (
	// SysJobModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysJobModel.
	SysJobModel interface {
		sysJobModel
		withSession(session sqlx.Session) SysJobModel
	}

	customSysJobModel struct {
		*defaultSysJobModel
	}
)

// NewSysJobModel returns a model for the database table.
func NewSysJobModel(conn sqlx.SqlConn) SysJobModel {
	return &customSysJobModel{
		defaultSysJobModel: newSysJobModel(conn),
	}
}

func (m *customSysJobModel) withSession(session sqlx.Session) SysJobModel {
	return NewSysJobModel(sqlx.NewSqlConnFromSession(session))
}
