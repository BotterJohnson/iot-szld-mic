package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysMenuPermissionModel = (*customSysMenuPermissionModel)(nil)

type (
	// SysMenuPermissionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysMenuPermissionModel.
	SysMenuPermissionModel interface {
		sysMenuPermissionModel
		withSession(session sqlx.Session) SysMenuPermissionModel
	}

	customSysMenuPermissionModel struct {
		*defaultSysMenuPermissionModel
	}
)

// NewSysMenuPermissionModel returns a model for the database table.
func NewSysMenuPermissionModel(conn sqlx.SqlConn) SysMenuPermissionModel {
	return &customSysMenuPermissionModel{
		defaultSysMenuPermissionModel: newSysMenuPermissionModel(conn),
	}
}

func (m *customSysMenuPermissionModel) withSession(session sqlx.Session) SysMenuPermissionModel {
	return NewSysMenuPermissionModel(sqlx.NewSqlConnFromSession(session))
}
