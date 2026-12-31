package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceModel = (*customDeviceModel)(nil)

type (
	// DeviceModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceModel.
	DeviceModel interface {
		deviceModel
		withSession(session sqlx.Session) DeviceModel
	}

	customDeviceModel struct {
		*defaultDeviceModel
	}
)

// NewDeviceModel returns a model for the database table.
func NewDeviceModel(conn sqlx.SqlConn) DeviceModel {
	return &customDeviceModel{
		defaultDeviceModel: newDeviceModel(conn),
	}
}

func (m *customDeviceModel) withSession(session sqlx.Session) DeviceModel {
	return NewDeviceModel(sqlx.NewSqlConnFromSession(session))
}
