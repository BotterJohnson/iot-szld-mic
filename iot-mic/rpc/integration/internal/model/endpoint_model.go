package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ EndpointModel = (*customEndpointModel)(nil)

type (
	// EndpointModel is an interface to be customized, add more methods here,
	// and implement the added methods in customEndpointModel.
	EndpointModel interface {
		endpointModel
		withSession(session sqlx.Session) EndpointModel
	}

	customEndpointModel struct {
		*defaultEndpointModel
	}
)

// NewEndpointModel returns a model for the database table.
func NewEndpointModel(conn sqlx.SqlConn) EndpointModel {
	return &customEndpointModel{
		defaultEndpointModel: newEndpointModel(conn),
	}
}

func (m *customEndpointModel) withSession(session sqlx.Session) EndpointModel {
	return NewEndpointModel(sqlx.NewSqlConnFromSession(session))
}
