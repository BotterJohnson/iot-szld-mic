package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ GrantDeviceModel = (*customGrantDeviceModel)(nil)

type (
	// GrantDeviceModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGrantDeviceModel.
	GrantDeviceModel interface {
		grantDeviceModel
		withSession(session sqlx.Session) GrantDeviceModel
	}

	customGrantDeviceModel struct {
		*defaultGrantDeviceModel
	}
)

// NewGrantDeviceModel returns a model for the database table.
func NewGrantDeviceModel(conn sqlx.SqlConn) GrantDeviceModel {
	return &customGrantDeviceModel{
		defaultGrantDeviceModel: newGrantDeviceModel(conn),
	}
}

func (m *customGrantDeviceModel) withSession(session sqlx.Session) GrantDeviceModel {
	return NewGrantDeviceModel(sqlx.NewSqlConnFromSession(session))
}
