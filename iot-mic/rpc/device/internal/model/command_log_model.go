package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ CommandLogModel = (*customCommandLogModel)(nil)

type (
	// CommandLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCommandLogModel.
	CommandLogModel interface {
		commandLogModel
		withSession(session sqlx.Session) CommandLogModel
	}

	customCommandLogModel struct {
		*defaultCommandLogModel
	}
)

// NewCommandLogModel returns a model for the database table.
func NewCommandLogModel(conn sqlx.SqlConn) CommandLogModel {
	return &customCommandLogModel{
		defaultCommandLogModel: newCommandLogModel(conn),
	}
}

func (m *customCommandLogModel) withSession(session sqlx.Session) CommandLogModel {
	return NewCommandLogModel(sqlx.NewSqlConnFromSession(session))
}
