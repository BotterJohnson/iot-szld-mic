package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ApiGrantModel = (*customApiGrantModel)(nil)

type (
	// ApiGrantModel is an interface to be customized, add more methods here,
	// and implement the added methods in customApiGrantModel.
	ApiGrantModel interface {
		apiGrantModel
		withSession(session sqlx.Session) ApiGrantModel
	}

	customApiGrantModel struct {
		*defaultApiGrantModel
	}
)

// NewApiGrantModel returns a model for the database table.
func NewApiGrantModel(conn sqlx.SqlConn) ApiGrantModel {
	return &customApiGrantModel{
		defaultApiGrantModel: newApiGrantModel(conn),
	}
}

func (m *customApiGrantModel) withSession(session sqlx.Session) ApiGrantModel {
	return NewApiGrantModel(sqlx.NewSqlConnFromSession(session))
}
