package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysRoleFieldModel = (*customSysRoleFieldModel)(nil)

type (
	// SysRoleFieldModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysRoleFieldModel.
	SysRoleFieldModel interface {
		sysRoleFieldModel
		withSession(session sqlx.Session) SysRoleFieldModel
	}

	customSysRoleFieldModel struct {
		*defaultSysRoleFieldModel
	}
)

// NewSysRoleFieldModel returns a model for the database table.
func NewSysRoleFieldModel(conn sqlx.SqlConn) SysRoleFieldModel {
	return &customSysRoleFieldModel{
		defaultSysRoleFieldModel: newSysRoleFieldModel(conn),
	}
}

func (m *customSysRoleFieldModel) withSession(session sqlx.Session) SysRoleFieldModel {
	return NewSysRoleFieldModel(sqlx.NewSqlConnFromSession(session))
}
