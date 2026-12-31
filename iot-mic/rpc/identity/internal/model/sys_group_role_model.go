package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysGroupRoleModel = (*customSysGroupRoleModel)(nil)

type (
	// SysGroupRoleModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysGroupRoleModel.
	SysGroupRoleModel interface {
		sysGroupRoleModel
		withSession(session sqlx.Session) SysGroupRoleModel
	}

	customSysGroupRoleModel struct {
		*defaultSysGroupRoleModel
	}
)

// NewSysGroupRoleModel returns a model for the database table.
func NewSysGroupRoleModel(conn sqlx.SqlConn) SysGroupRoleModel {
	return &customSysGroupRoleModel{
		defaultSysGroupRoleModel: newSysGroupRoleModel(conn),
	}
}

func (m *customSysGroupRoleModel) withSession(session sqlx.Session) SysGroupRoleModel {
	return NewSysGroupRoleModel(sqlx.NewSqlConnFromSession(session))
}
