package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LocationTaskModel = (*customLocationTaskModel)(nil)

type (
	// LocationTaskModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLocationTaskModel.
	LocationTaskModel interface {
		locationTaskModel
		withSession(session sqlx.Session) LocationTaskModel
	}

	customLocationTaskModel struct {
		*defaultLocationTaskModel
	}
)

// NewLocationTaskModel returns a model for the database table.
func NewLocationTaskModel(conn sqlx.SqlConn) LocationTaskModel {
	return &customLocationTaskModel{
		defaultLocationTaskModel: newLocationTaskModel(conn),
	}
}

func (m *customLocationTaskModel) withSession(session sqlx.Session) LocationTaskModel {
	return NewLocationTaskModel(sqlx.NewSqlConnFromSession(session))
}
