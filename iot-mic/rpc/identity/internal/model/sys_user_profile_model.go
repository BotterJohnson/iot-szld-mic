package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysUserProfileModel = (*customSysUserProfileModel)(nil)

type (
	// SysUserProfileModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysUserProfileModel.
	SysUserProfileModel interface {
		sysUserProfileModel
		withSession(session sqlx.Session) SysUserProfileModel
	}

	customSysUserProfileModel struct {
		*defaultSysUserProfileModel
	}
)

// NewSysUserProfileModel returns a model for the database table.
func NewSysUserProfileModel(conn sqlx.SqlConn) SysUserProfileModel {
	return &customSysUserProfileModel{
		defaultSysUserProfileModel: newSysUserProfileModel(conn),
	}
}

func (m *customSysUserProfileModel) withSession(session sqlx.Session) SysUserProfileModel {
	return NewSysUserProfileModel(sqlx.NewSqlConnFromSession(session))
}
