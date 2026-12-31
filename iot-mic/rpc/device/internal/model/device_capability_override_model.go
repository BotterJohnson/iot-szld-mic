package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceCapabilityOverrideModel = (*customDeviceCapabilityOverrideModel)(nil)

type (
	// DeviceCapabilityOverrideModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceCapabilityOverrideModel.
	DeviceCapabilityOverrideModel interface {
		deviceCapabilityOverrideModel
		withSession(session sqlx.Session) DeviceCapabilityOverrideModel
	}

	customDeviceCapabilityOverrideModel struct {
		*defaultDeviceCapabilityOverrideModel
	}
)

// NewDeviceCapabilityOverrideModel returns a model for the database table.
func NewDeviceCapabilityOverrideModel(conn sqlx.SqlConn) DeviceCapabilityOverrideModel {
	return &customDeviceCapabilityOverrideModel{
		defaultDeviceCapabilityOverrideModel: newDeviceCapabilityOverrideModel(conn),
	}
}

func (m *customDeviceCapabilityOverrideModel) withSession(session sqlx.Session) DeviceCapabilityOverrideModel {
	return NewDeviceCapabilityOverrideModel(sqlx.NewSqlConnFromSession(session))
}
