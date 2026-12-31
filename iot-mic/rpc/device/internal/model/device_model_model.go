package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceModelModel = (*customDeviceModelModel)(nil)

type (
	// DeviceModelModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceModelModel.
	DeviceModelModel interface {
		deviceModelModel
		withSession(session sqlx.Session) DeviceModelModel
	}

	customDeviceModelModel struct {
		*defaultDeviceModelModel
	}
)

// NewDeviceModelModel returns a model for the database table.
func NewDeviceModelModel(conn sqlx.SqlConn) DeviceModelModel {
	return &customDeviceModelModel{
		defaultDeviceModelModel: newDeviceModelModel(conn),
	}
}

func (m *customDeviceModelModel) withSession(session sqlx.Session) DeviceModelModel {
	return NewDeviceModelModel(sqlx.NewSqlConnFromSession(session))
}
