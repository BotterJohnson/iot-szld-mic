package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ FirmwareModel = (*customFirmwareModel)(nil)

type (
	// FirmwareModel is an interface to be customized, add more methods here,
	// and implement the added methods in customFirmwareModel.
	FirmwareModel interface {
		firmwareModel
		withSession(session sqlx.Session) FirmwareModel
	}

	customFirmwareModel struct {
		*defaultFirmwareModel
	}
)

// NewFirmwareModel returns a model for the database table.
func NewFirmwareModel(conn sqlx.SqlConn) FirmwareModel {
	return &customFirmwareModel{
		defaultFirmwareModel: newFirmwareModel(conn),
	}
}

func (m *customFirmwareModel) withSession(session sqlx.Session) FirmwareModel {
	return NewFirmwareModel(sqlx.NewSqlConnFromSession(session))
}
