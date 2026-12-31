package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceProductModel = (*customDeviceProductModel)(nil)

type (
	// DeviceProductModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceProductModel.
	DeviceProductModel interface {
		deviceProductModel
		withSession(session sqlx.Session) DeviceProductModel
	}

	customDeviceProductModel struct {
		*defaultDeviceProductModel
	}
)

// NewDeviceProductModel returns a model for the database table.
func NewDeviceProductModel(conn sqlx.SqlConn) DeviceProductModel {
	return &customDeviceProductModel{
		defaultDeviceProductModel: newDeviceProductModel(conn),
	}
}

func (m *customDeviceProductModel) withSession(session sqlx.Session) DeviceProductModel {
	return NewDeviceProductModel(sqlx.NewSqlConnFromSession(session))
}
