package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ReportModel = (*customReportModel)(nil)

type (
	// ReportModel is an interface to be customized, add more methods here,
	// and implement the added methods in customReportModel.
	ReportModel interface {
		reportModel
		withSession(session sqlx.Session) ReportModel
	}

	customReportModel struct {
		*defaultReportModel
	}
)

// NewReportModel returns a model for the database table.
func NewReportModel(conn sqlx.SqlConn) ReportModel {
	return &customReportModel{
		defaultReportModel: newReportModel(conn),
	}
}

func (m *customReportModel) withSession(session sqlx.Session) ReportModel {
	return NewReportModel(sqlx.NewSqlConnFromSession(session))
}
