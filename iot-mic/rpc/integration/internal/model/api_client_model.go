package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ApiClientModel = (*customApiClientModel)(nil)

type (
	// ApiClientModel is an interface to be customized, add more methods here,
	// and implement the added methods in customApiClientModel.
	ApiClientModel interface {
		apiClientModel
		withSession(session sqlx.Session) ApiClientModel
	}

	customApiClientModel struct {
		*defaultApiClientModel
	}
)

// NewApiClientModel returns a model for the database table.
func NewApiClientModel(conn sqlx.SqlConn) ApiClientModel {
	return &customApiClientModel{
		defaultApiClientModel: newApiClientModel(conn),
	}
}

func (m *customApiClientModel) withSession(session sqlx.Session) ApiClientModel {
	return NewApiClientModel(sqlx.NewSqlConnFromSession(session))
}
