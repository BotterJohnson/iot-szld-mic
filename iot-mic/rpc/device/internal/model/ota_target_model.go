package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ OtaTargetModel = (*customOtaTargetModel)(nil)

type (
	// OtaTargetModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOtaTargetModel.
	OtaTargetModel interface {
		otaTargetModel
		withSession(session sqlx.Session) OtaTargetModel
	}

	customOtaTargetModel struct {
		*defaultOtaTargetModel
	}
)

// NewOtaTargetModel returns a model for the database table.
func NewOtaTargetModel(conn sqlx.SqlConn) OtaTargetModel {
	return &customOtaTargetModel{
		defaultOtaTargetModel: newOtaTargetModel(conn),
	}
}

func (m *customOtaTargetModel) withSession(session sqlx.Session) OtaTargetModel {
	return NewOtaTargetModel(sqlx.NewSqlConnFromSession(session))
}
