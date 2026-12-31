package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysFileModel = (*customSysFileModel)(nil)

type (
	// SysFileModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysFileModel.
	SysFileModel interface {
		sysFileModel
		withSession(session sqlx.Session) SysFileModel
	}

	customSysFileModel struct {
		*defaultSysFileModel
	}
)

// NewSysFileModel returns a model for the database table.
func NewSysFileModel(conn sqlx.SqlConn) SysFileModel {
	return &customSysFileModel{
		defaultSysFileModel: newSysFileModel(conn),
	}
}

func (m *customSysFileModel) withSession(session sqlx.Session) SysFileModel {
	return NewSysFileModel(sqlx.NewSqlConnFromSession(session))
}
