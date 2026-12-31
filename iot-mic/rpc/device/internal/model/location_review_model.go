package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LocationReviewModel = (*customLocationReviewModel)(nil)

type (
	// LocationReviewModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLocationReviewModel.
	LocationReviewModel interface {
		locationReviewModel
		withSession(session sqlx.Session) LocationReviewModel
	}

	customLocationReviewModel struct {
		*defaultLocationReviewModel
	}
)

// NewLocationReviewModel returns a model for the database table.
func NewLocationReviewModel(conn sqlx.SqlConn) LocationReviewModel {
	return &customLocationReviewModel{
		defaultLocationReviewModel: newLocationReviewModel(conn),
	}
}

func (m *customLocationReviewModel) withSession(session sqlx.Session) LocationReviewModel {
	return NewLocationReviewModel(sqlx.NewSqlConnFromSession(session))
}
