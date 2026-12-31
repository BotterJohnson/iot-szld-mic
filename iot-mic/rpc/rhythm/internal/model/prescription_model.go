package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ PrescriptionModel = (*customPrescriptionModel)(nil)

type (
	// PrescriptionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPrescriptionModel.
	PrescriptionModel interface {
		prescriptionModel
		withSession(session sqlx.Session) PrescriptionModel
	}

	customPrescriptionModel struct {
		*defaultPrescriptionModel
	}
)

// NewPrescriptionModel returns a model for the database table.
func NewPrescriptionModel(conn sqlx.SqlConn) PrescriptionModel {
	return &customPrescriptionModel{
		defaultPrescriptionModel: newPrescriptionModel(conn),
	}
}

func (m *customPrescriptionModel) withSession(session sqlx.Session) PrescriptionModel {
	return NewPrescriptionModel(sqlx.NewSqlConnFromSession(session))
}
