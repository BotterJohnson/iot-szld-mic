package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ RepairRecordModel = (*customRepairRecordModel)(nil)

type (
	// RepairRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRepairRecordModel.
	RepairRecordModel interface {
		repairRecordModel
		withSession(session sqlx.Session) RepairRecordModel
	}

	customRepairRecordModel struct {
		*defaultRepairRecordModel
	}
)

// NewRepairRecordModel returns a model for the database table.
func NewRepairRecordModel(conn sqlx.SqlConn) RepairRecordModel {
	return &customRepairRecordModel{
		defaultRepairRecordModel: newRepairRecordModel(conn),
	}
}

func (m *customRepairRecordModel) withSession(session sqlx.Session) RepairRecordModel {
	return NewRepairRecordModel(sqlx.NewSqlConnFromSession(session))
}
