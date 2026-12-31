package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ EventModel = (*customEventModel)(nil)

type (
	// EventModel is an interface to be customized, add more methods here,
	// and implement the added methods in customEventModel.
	EventModel interface {
		eventModel
		withSession(session sqlx.Session) EventModel
	}

	customEventModel struct {
		*defaultEventModel
	}
)

// NewEventModel returns a model for the database table.
func NewEventModel(conn sqlx.SqlConn) EventModel {
	return &customEventModel{
		defaultEventModel: newEventModel(conn),
	}
}

func (m *customEventModel) withSession(session sqlx.Session) EventModel {
	return NewEventModel(sqlx.NewSqlConnFromSession(session))
}
