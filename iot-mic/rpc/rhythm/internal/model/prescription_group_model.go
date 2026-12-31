package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ PrescriptionGroupModel = (*customPrescriptionGroupModel)(nil)

type (
	// PrescriptionGroupModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPrescriptionGroupModel.
	PrescriptionGroupModel interface {
		prescriptionGroupModel
		withSession(session sqlx.Session) PrescriptionGroupModel
	}

	customPrescriptionGroupModel struct {
		*defaultPrescriptionGroupModel
	}
)

// NewPrescriptionGroupModel returns a model for the database table.
func NewPrescriptionGroupModel(conn sqlx.SqlConn) PrescriptionGroupModel {
	return &customPrescriptionGroupModel{
		defaultPrescriptionGroupModel: newPrescriptionGroupModel(conn),
	}
}

func (m *customPrescriptionGroupModel) withSession(session sqlx.Session) PrescriptionGroupModel {
	return NewPrescriptionGroupModel(sqlx.NewSqlConnFromSession(session))
}
