package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ OtaTaskModel = (*customOtaTaskModel)(nil)

type (
	// OtaTaskModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOtaTaskModel.
	OtaTaskModel interface {
		otaTaskModel
		withSession(session sqlx.Session) OtaTaskModel
	}

	customOtaTaskModel struct {
		*defaultOtaTaskModel
	}
)

// NewOtaTaskModel returns a model for the database table.
func NewOtaTaskModel(conn sqlx.SqlConn) OtaTaskModel {
	return &customOtaTaskModel{
		defaultOtaTaskModel: newOtaTaskModel(conn),
	}
}

func (m *customOtaTaskModel) withSession(session sqlx.Session) OtaTaskModel {
	return NewOtaTaskModel(sqlx.NewSqlConnFromSession(session))
}
