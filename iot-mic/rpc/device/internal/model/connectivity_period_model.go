package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ConnectivityPeriodModel = (*customConnectivityPeriodModel)(nil)

type (
	// ConnectivityPeriodModel is an interface to be customized, add more methods here,
	// and implement the added methods in customConnectivityPeriodModel.
	ConnectivityPeriodModel interface {
		connectivityPeriodModel
		withSession(session sqlx.Session) ConnectivityPeriodModel
	}

	customConnectivityPeriodModel struct {
		*defaultConnectivityPeriodModel
	}
)

// NewConnectivityPeriodModel returns a model for the database table.
func NewConnectivityPeriodModel(conn sqlx.SqlConn) ConnectivityPeriodModel {
	return &customConnectivityPeriodModel{
		defaultConnectivityPeriodModel: newConnectivityPeriodModel(conn),
	}
}

func (m *customConnectivityPeriodModel) withSession(session sqlx.Session) ConnectivityPeriodModel {
	return NewConnectivityPeriodModel(sqlx.NewSqlConnFromSession(session))
}
