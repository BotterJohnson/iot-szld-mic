package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceModeModel = (*customDeviceModeModel)(nil)

type (
	// DeviceModeModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceModeModel.
	DeviceModeModel interface {
		deviceModeModel
		withSession(session sqlx.Session) DeviceModeModel
	}

	customDeviceModeModel struct {
		*defaultDeviceModeModel
	}
)

// NewDeviceModeModel returns a model for the database table.
func NewDeviceModeModel(conn sqlx.SqlConn) DeviceModeModel {
	return &customDeviceModeModel{
		defaultDeviceModeModel: newDeviceModeModel(conn),
	}
}

func (m *customDeviceModeModel) withSession(session sqlx.Session) DeviceModeModel {
	return NewDeviceModeModel(sqlx.NewSqlConnFromSession(session))
}
