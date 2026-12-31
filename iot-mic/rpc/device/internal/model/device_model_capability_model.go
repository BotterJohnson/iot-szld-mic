package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceModelCapabilityModel = (*customDeviceModelCapabilityModel)(nil)

type (
	// DeviceModelCapabilityModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceModelCapabilityModel.
	DeviceModelCapabilityModel interface {
		deviceModelCapabilityModel
		withSession(session sqlx.Session) DeviceModelCapabilityModel
	}

	customDeviceModelCapabilityModel struct {
		*defaultDeviceModelCapabilityModel
	}
)

// NewDeviceModelCapabilityModel returns a model for the database table.
func NewDeviceModelCapabilityModel(conn sqlx.SqlConn) DeviceModelCapabilityModel {
	return &customDeviceModelCapabilityModel{
		defaultDeviceModelCapabilityModel: newDeviceModelCapabilityModel(conn),
	}
}

func (m *customDeviceModelCapabilityModel) withSession(session sqlx.Session) DeviceModelCapabilityModel {
	return NewDeviceModelCapabilityModel(sqlx.NewSqlConnFromSession(session))
}
