package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysRoleDeviceModel = (*customSysRoleDeviceModel)(nil)

type (
	// SysRoleDeviceModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysRoleDeviceModel.
	SysRoleDeviceModel interface {
		sysRoleDeviceModel
		withSession(session sqlx.Session) SysRoleDeviceModel
	}

	customSysRoleDeviceModel struct {
		*defaultSysRoleDeviceModel
	}
)

// NewSysRoleDeviceModel returns a model for the database table.
func NewSysRoleDeviceModel(conn sqlx.SqlConn) SysRoleDeviceModel {
	return &customSysRoleDeviceModel{
		defaultSysRoleDeviceModel: newSysRoleDeviceModel(conn),
	}
}

func (m *customSysRoleDeviceModel) withSession(session sqlx.Session) SysRoleDeviceModel {
	return NewSysRoleDeviceModel(sqlx.NewSqlConnFromSession(session))
}
