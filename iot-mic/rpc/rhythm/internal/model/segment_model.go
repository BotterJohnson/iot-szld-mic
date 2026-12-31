package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SegmentModel = (*customSegmentModel)(nil)

type (
	// SegmentModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSegmentModel.
	SegmentModel interface {
		segmentModel
		withSession(session sqlx.Session) SegmentModel
	}

	customSegmentModel struct {
		*defaultSegmentModel
	}
)

// NewSegmentModel returns a model for the database table.
func NewSegmentModel(conn sqlx.SqlConn) SegmentModel {
	return &customSegmentModel{
		defaultSegmentModel: newSegmentModel(conn),
	}
}

func (m *customSegmentModel) withSession(session sqlx.Session) SegmentModel {
	return NewSegmentModel(sqlx.NewSqlConnFromSession(session))
}
