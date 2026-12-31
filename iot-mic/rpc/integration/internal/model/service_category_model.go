package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ServiceCategoryModel = (*customServiceCategoryModel)(nil)

type (
	// ServiceCategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customServiceCategoryModel.
	ServiceCategoryModel interface {
		serviceCategoryModel
		withSession(session sqlx.Session) ServiceCategoryModel
	}

	customServiceCategoryModel struct {
		*defaultServiceCategoryModel
	}
)

// NewServiceCategoryModel returns a model for the database table.
func NewServiceCategoryModel(conn sqlx.SqlConn) ServiceCategoryModel {
	return &customServiceCategoryModel{
		defaultServiceCategoryModel: newServiceCategoryModel(conn),
	}
}

func (m *customServiceCategoryModel) withSession(session sqlx.Session) ServiceCategoryModel {
	return NewServiceCategoryModel(sqlx.NewSqlConnFromSession(session))
}
