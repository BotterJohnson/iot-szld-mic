package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysConfigGroupModel = (*customSysConfigGroupModel)(nil)

type (
	// SysConfigGroupModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysConfigGroupModel.
	SysConfigGroupModel interface {
		sysConfigGroupModel
		withSession(session sqlx.Session) SysConfigGroupModel
	}

	customSysConfigGroupModel struct {
		*defaultSysConfigGroupModel
	}
)

// NewSysConfigGroupModel returns a model for the database table.
func NewSysConfigGroupModel(conn sqlx.SqlConn) SysConfigGroupModel {
	return &customSysConfigGroupModel{
		defaultSysConfigGroupModel: newSysConfigGroupModel(conn),
	}
}

func (m *customSysConfigGroupModel) withSession(session sqlx.Session) SysConfigGroupModel {
	return NewSysConfigGroupModel(sqlx.NewSqlConnFromSession(session))
}
