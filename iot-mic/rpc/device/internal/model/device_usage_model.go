package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceUsageModel = (*customDeviceUsageModel)(nil)

type (
	// DeviceUsageModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceUsageModel.
	DeviceUsageModel interface {
		deviceUsageModel
		withSession(session sqlx.Session) DeviceUsageModel
	}

	customDeviceUsageModel struct {
		*defaultDeviceUsageModel
	}
)

// NewDeviceUsageModel returns a model for the database table.
func NewDeviceUsageModel(conn sqlx.SqlConn) DeviceUsageModel {
	return &customDeviceUsageModel{
		defaultDeviceUsageModel: newDeviceUsageModel(conn),
	}
}

func (m *customDeviceUsageModel) withSession(session sqlx.Session) DeviceUsageModel {
	return NewDeviceUsageModel(sqlx.NewSqlConnFromSession(session))
}
