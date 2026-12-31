package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysFileCategoryModel = (*customSysFileCategoryModel)(nil)

type (
	// SysFileCategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysFileCategoryModel.
	SysFileCategoryModel interface {
		sysFileCategoryModel
		withSession(session sqlx.Session) SysFileCategoryModel
	}

	customSysFileCategoryModel struct {
		*defaultSysFileCategoryModel
	}
)

// NewSysFileCategoryModel returns a model for the database table.
func NewSysFileCategoryModel(conn sqlx.SqlConn) SysFileCategoryModel {
	return &customSysFileCategoryModel{
		defaultSysFileCategoryModel: newSysFileCategoryModel(conn),
	}
}

func (m *customSysFileCategoryModel) withSession(session sqlx.Session) SysFileCategoryModel {
	return NewSysFileCategoryModel(sqlx.NewSqlConnFromSession(session))
}
