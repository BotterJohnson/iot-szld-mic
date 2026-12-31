package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceHardwareModel = (*customDeviceHardwareModel)(nil)

type (
	// DeviceHardwareModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceHardwareModel.
	DeviceHardwareModel interface {
		deviceHardwareModel
		withSession(session sqlx.Session) DeviceHardwareModel
	}

	customDeviceHardwareModel struct {
		*defaultDeviceHardwareModel
	}
)

// NewDeviceHardwareModel returns a model for the database table.
func NewDeviceHardwareModel(conn sqlx.SqlConn) DeviceHardwareModel {
	return &customDeviceHardwareModel{
		defaultDeviceHardwareModel: newDeviceHardwareModel(conn),
	}
}

func (m *customDeviceHardwareModel) withSession(session sqlx.Session) DeviceHardwareModel {
	return NewDeviceHardwareModel(sqlx.NewSqlConnFromSession(session))
}
