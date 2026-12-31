package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ReleaseCategoryModel = (*customReleaseCategoryModel)(nil)

type (
	// ReleaseCategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customReleaseCategoryModel.
	ReleaseCategoryModel interface {
		releaseCategoryModel
		withSession(session sqlx.Session) ReleaseCategoryModel
	}

	customReleaseCategoryModel struct {
		*defaultReleaseCategoryModel
	}
)

// NewReleaseCategoryModel returns a model for the database table.
func NewReleaseCategoryModel(conn sqlx.SqlConn) ReleaseCategoryModel {
	return &customReleaseCategoryModel{
		defaultReleaseCategoryModel: newReleaseCategoryModel(conn),
	}
}

func (m *customReleaseCategoryModel) withSession(session sqlx.Session) ReleaseCategoryModel {
	return NewReleaseCategoryModel(sqlx.NewSqlConnFromSession(session))
}
