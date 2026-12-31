package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceStateModel = (*customDeviceStateModel)(nil)

type (
	// DeviceStateModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceStateModel.
	DeviceStateModel interface {
		deviceStateModel
		withSession(session sqlx.Session) DeviceStateModel
	}

	customDeviceStateModel struct {
		*defaultDeviceStateModel
	}
)

// NewDeviceStateModel returns a model for the database table.
func NewDeviceStateModel(conn sqlx.SqlConn) DeviceStateModel {
	return &customDeviceStateModel{
		defaultDeviceStateModel: newDeviceStateModel(conn),
	}
}

func (m *customDeviceStateModel) withSession(session sqlx.Session) DeviceStateModel {
	return NewDeviceStateModel(sqlx.NewSqlConnFromSession(session))
}
