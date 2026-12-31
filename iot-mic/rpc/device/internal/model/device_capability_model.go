package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceCapabilityModel = (*customDeviceCapabilityModel)(nil)

type (
	// DeviceCapabilityModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceCapabilityModel.
	DeviceCapabilityModel interface {
		deviceCapabilityModel
		withSession(session sqlx.Session) DeviceCapabilityModel
	}

	customDeviceCapabilityModel struct {
		*defaultDeviceCapabilityModel
	}
)

// NewDeviceCapabilityModel returns a model for the database table.
func NewDeviceCapabilityModel(conn sqlx.SqlConn) DeviceCapabilityModel {
	return &customDeviceCapabilityModel{
		defaultDeviceCapabilityModel: newDeviceCapabilityModel(conn),
	}
}

func (m *customDeviceCapabilityModel) withSession(session sqlx.Session) DeviceCapabilityModel {
	return NewDeviceCapabilityModel(sqlx.NewSqlConnFromSession(session))
}
