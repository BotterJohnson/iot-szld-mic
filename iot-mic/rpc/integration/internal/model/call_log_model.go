package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ CallLogModel = (*customCallLogModel)(nil)

type (
	// CallLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCallLogModel.
	CallLogModel interface {
		callLogModel
		withSession(session sqlx.Session) CallLogModel
	}

	customCallLogModel struct {
		*defaultCallLogModel
	}
)

// NewCallLogModel returns a model for the database table.
func NewCallLogModel(conn sqlx.SqlConn) CallLogModel {
	return &customCallLogModel{
		defaultCallLogModel: newCallLogModel(conn),
	}
}

func (m *customCallLogModel) withSession(session sqlx.Session) CallLogModel {
	return NewCallLogModel(sqlx.NewSqlConnFromSession(session))
}
