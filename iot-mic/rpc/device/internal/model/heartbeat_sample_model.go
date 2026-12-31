package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ HeartbeatSampleModel = (*customHeartbeatSampleModel)(nil)

type (
	// HeartbeatSampleModel is an interface to be customized, add more methods here,
	// and implement the added methods in customHeartbeatSampleModel.
	HeartbeatSampleModel interface {
		heartbeatSampleModel
		withSession(session sqlx.Session) HeartbeatSampleModel
	}

	customHeartbeatSampleModel struct {
		*defaultHeartbeatSampleModel
	}
)

// NewHeartbeatSampleModel returns a model for the database table.
func NewHeartbeatSampleModel(conn sqlx.SqlConn) HeartbeatSampleModel {
	return &customHeartbeatSampleModel{
		defaultHeartbeatSampleModel: newHeartbeatSampleModel(conn),
	}
}

func (m *customHeartbeatSampleModel) withSession(session sqlx.Session) HeartbeatSampleModel {
	return NewHeartbeatSampleModel(sqlx.NewSqlConnFromSession(session))
}
