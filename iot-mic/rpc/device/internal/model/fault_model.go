package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ FaultModel = (*customFaultModel)(nil)

type (
	// FaultModel is an interface to be customized, add more methods here,
	// and implement the added methods in customFaultModel.
	FaultModel interface {
		faultModel
		withSession(session sqlx.Session) FaultModel
	}

	customFaultModel struct {
		*defaultFaultModel
	}
)

// NewFaultModel returns a model for the database table.
func NewFaultModel(conn sqlx.SqlConn) FaultModel {
	return &customFaultModel{
		defaultFaultModel: newFaultModel(conn),
	}
}

func (m *customFaultModel) withSession(session sqlx.Session) FaultModel {
	return NewFaultModel(sqlx.NewSqlConnFromSession(session))
}
