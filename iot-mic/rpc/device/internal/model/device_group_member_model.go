package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceGroupMemberModel = (*customDeviceGroupMemberModel)(nil)

type (
	// DeviceGroupMemberModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceGroupMemberModel.
	DeviceGroupMemberModel interface {
		deviceGroupMemberModel
		withSession(session sqlx.Session) DeviceGroupMemberModel
	}

	customDeviceGroupMemberModel struct {
		*defaultDeviceGroupMemberModel
	}
)

// NewDeviceGroupMemberModel returns a model for the database table.
func NewDeviceGroupMemberModel(conn sqlx.SqlConn) DeviceGroupMemberModel {
	return &customDeviceGroupMemberModel{
		defaultDeviceGroupMemberModel: newDeviceGroupMemberModel(conn),
	}
}

func (m *customDeviceGroupMemberModel) withSession(session sqlx.Session) DeviceGroupMemberModel {
	return NewDeviceGroupMemberModel(sqlx.NewSqlConnFromSession(session))
}
