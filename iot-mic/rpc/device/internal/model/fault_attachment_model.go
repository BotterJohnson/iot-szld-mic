package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ FaultAttachmentModel = (*customFaultAttachmentModel)(nil)

type (
	// FaultAttachmentModel is an interface to be customized, add more methods here,
	// and implement the added methods in customFaultAttachmentModel.
	FaultAttachmentModel interface {
		faultAttachmentModel
		withSession(session sqlx.Session) FaultAttachmentModel
	}

	customFaultAttachmentModel struct {
		*defaultFaultAttachmentModel
	}
)

// NewFaultAttachmentModel returns a model for the database table.
func NewFaultAttachmentModel(conn sqlx.SqlConn) FaultAttachmentModel {
	return &customFaultAttachmentModel{
		defaultFaultAttachmentModel: newFaultAttachmentModel(conn),
	}
}

func (m *customFaultAttachmentModel) withSession(session sqlx.Session) FaultAttachmentModel {
	return NewFaultAttachmentModel(sqlx.NewSqlConnFromSession(session))
}
