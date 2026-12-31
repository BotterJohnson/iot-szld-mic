package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceLifecycleLogModel = (*customDeviceLifecycleLogModel)(nil)

type (
	// DeviceLifecycleLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceLifecycleLogModel.
	DeviceLifecycleLogModel interface {
		deviceLifecycleLogModel
		withSession(session sqlx.Session) DeviceLifecycleLogModel
	}

	customDeviceLifecycleLogModel struct {
		*defaultDeviceLifecycleLogModel
	}
)

// NewDeviceLifecycleLogModel returns a model for the database table.
func NewDeviceLifecycleLogModel(conn sqlx.SqlConn) DeviceLifecycleLogModel {
	return &customDeviceLifecycleLogModel{
		defaultDeviceLifecycleLogModel: newDeviceLifecycleLogModel(conn),
	}
}

func (m *customDeviceLifecycleLogModel) withSession(session sqlx.Session) DeviceLifecycleLogModel {
	return NewDeviceLifecycleLogModel(sqlx.NewSqlConnFromSession(session))
}
