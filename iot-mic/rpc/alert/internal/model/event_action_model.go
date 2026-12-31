package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ EventActionModel = (*customEventActionModel)(nil)

type (
	// EventActionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customEventActionModel.
	EventActionModel interface {
		eventActionModel
		withSession(session sqlx.Session) EventActionModel
	}

	customEventActionModel struct {
		*defaultEventActionModel
	}
)

// NewEventActionModel returns a model for the database table.
func NewEventActionModel(conn sqlx.SqlConn) EventActionModel {
	return &customEventActionModel{
		defaultEventActionModel: newEventActionModel(conn),
	}
}

func (m *customEventActionModel) withSession(session sqlx.Session) EventActionModel {
	return NewEventActionModel(sqlx.NewSqlConnFromSession(session))
}
