package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ModeModelModel = (*customModeModelModel)(nil)

type (
	// ModeModelModel is an interface to be customized, add more methods here,
	// and implement the added methods in customModeModelModel.
	ModeModelModel interface {
		modeModelModel
		withSession(session sqlx.Session) ModeModelModel
	}

	customModeModelModel struct {
		*defaultModeModelModel
	}
)

// NewModeModelModel returns a model for the database table.
func NewModeModelModel(conn sqlx.SqlConn) ModeModelModel {
	return &customModeModelModel{
		defaultModeModelModel: newModeModelModel(conn),
	}
}

func (m *customModeModelModel) withSession(session sqlx.Session) ModeModelModel {
	return NewModeModelModel(sqlx.NewSqlConnFromSession(session))
}
