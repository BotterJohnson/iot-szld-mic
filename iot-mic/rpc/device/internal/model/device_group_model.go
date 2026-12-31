package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceGroupModel = (*customDeviceGroupModel)(nil)

type (
	// DeviceGroupModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceGroupModel.
	DeviceGroupModel interface {
		deviceGroupModel
		withSession(session sqlx.Session) DeviceGroupModel
	}

	customDeviceGroupModel struct {
		*defaultDeviceGroupModel
	}
)

// NewDeviceGroupModel returns a model for the database table.
func NewDeviceGroupModel(conn sqlx.SqlConn) DeviceGroupModel {
	return &customDeviceGroupModel{
		defaultDeviceGroupModel: newDeviceGroupModel(conn),
	}
}

func (m *customDeviceGroupModel) withSession(session sqlx.Session) DeviceGroupModel {
	return NewDeviceGroupModel(sqlx.NewSqlConnFromSession(session))
}
