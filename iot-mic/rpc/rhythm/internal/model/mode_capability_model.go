package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ModeCapabilityModel = (*customModeCapabilityModel)(nil)

type (
	// ModeCapabilityModel is an interface to be customized, add more methods here,
	// and implement the added methods in customModeCapabilityModel.
	ModeCapabilityModel interface {
		modeCapabilityModel
		withSession(session sqlx.Session) ModeCapabilityModel
	}

	customModeCapabilityModel struct {
		*defaultModeCapabilityModel
	}
)

// NewModeCapabilityModel returns a model for the database table.
func NewModeCapabilityModel(conn sqlx.SqlConn) ModeCapabilityModel {
	return &customModeCapabilityModel{
		defaultModeCapabilityModel: newModeCapabilityModel(conn),
	}
}

func (m *customModeCapabilityModel) withSession(session sqlx.Session) ModeCapabilityModel {
	return NewModeCapabilityModel(sqlx.NewSqlConnFromSession(session))
}
