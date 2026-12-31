package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ModeModel = (*customModeModel)(nil)

type (
	// ModeModel is an interface to be customized, add more methods here,
	// and implement the added methods in customModeModel.
	ModeModel interface {
		modeModel
		withSession(session sqlx.Session) ModeModel
	}

	customModeModel struct {
		*defaultModeModel
	}
)

// NewModeModel returns a model for the database table.
func NewModeModel(conn sqlx.SqlConn) ModeModel {
	return &customModeModel{
		defaultModeModel: newModeModel(conn),
	}
}

func (m *customModeModel) withSession(session sqlx.Session) ModeModel {
	return NewModeModel(sqlx.NewSqlConnFromSession(session))
}
