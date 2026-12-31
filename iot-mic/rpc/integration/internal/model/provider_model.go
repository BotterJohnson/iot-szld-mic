package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ProviderModel = (*customProviderModel)(nil)

type (
	// ProviderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customProviderModel.
	ProviderModel interface {
		providerModel
		withSession(session sqlx.Session) ProviderModel
	}

	customProviderModel struct {
		*defaultProviderModel
	}
)

// NewProviderModel returns a model for the database table.
func NewProviderModel(conn sqlx.SqlConn) ProviderModel {
	return &customProviderModel{
		defaultProviderModel: newProviderModel(conn),
	}
}

func (m *customProviderModel) withSession(session sqlx.Session) ProviderModel {
	return NewProviderModel(sqlx.NewSqlConnFromSession(session))
}
