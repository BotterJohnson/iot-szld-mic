package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysUserGroupModel = (*customSysUserGroupModel)(nil)

type (
	// SysUserGroupModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysUserGroupModel.
	SysUserGroupModel interface {
		sysUserGroupModel
		withSession(session sqlx.Session) SysUserGroupModel
	}

	customSysUserGroupModel struct {
		*defaultSysUserGroupModel
	}
)

// NewSysUserGroupModel returns a model for the database table.
func NewSysUserGroupModel(conn sqlx.SqlConn) SysUserGroupModel {
	return &customSysUserGroupModel{
		defaultSysUserGroupModel: newSysUserGroupModel(conn),
	}
}

func (m *customSysUserGroupModel) withSession(session sqlx.Session) SysUserGroupModel {
	return NewSysUserGroupModel(sqlx.NewSqlConnFromSession(session))
}
