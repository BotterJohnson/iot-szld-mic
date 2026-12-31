package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ OtaBatchModel = (*customOtaBatchModel)(nil)

type (
	// OtaBatchModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOtaBatchModel.
	OtaBatchModel interface {
		otaBatchModel
		withSession(session sqlx.Session) OtaBatchModel
	}

	customOtaBatchModel struct {
		*defaultOtaBatchModel
	}
)

// NewOtaBatchModel returns a model for the database table.
func NewOtaBatchModel(conn sqlx.SqlConn) OtaBatchModel {
	return &customOtaBatchModel{
		defaultOtaBatchModel: newOtaBatchModel(conn),
	}
}

func (m *customOtaBatchModel) withSession(session sqlx.Session) OtaBatchModel {
	return NewOtaBatchModel(sqlx.NewSqlConnFromSession(session))
}
