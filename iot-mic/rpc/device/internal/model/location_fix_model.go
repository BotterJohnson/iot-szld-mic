package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LocationFixModel = (*customLocationFixModel)(nil)

type (
	// LocationFixModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLocationFixModel.
	LocationFixModel interface {
		locationFixModel
		withSession(session sqlx.Session) LocationFixModel
	}

	customLocationFixModel struct {
		*defaultLocationFixModel
	}
)

// NewLocationFixModel returns a model for the database table.
func NewLocationFixModel(conn sqlx.SqlConn) LocationFixModel {
	return &customLocationFixModel{
		defaultLocationFixModel: newLocationFixModel(conn),
	}
}

func (m *customLocationFixModel) withSession(session sqlx.Session) LocationFixModel {
	return NewLocationFixModel(sqlx.NewSqlConnFromSession(session))
}
