package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ SysNoticeReadModel = (*customSysNoticeReadModel)(nil)

type (
	// SysNoticeReadModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSysNoticeReadModel.
	SysNoticeReadModel interface {
		sysNoticeReadModel
		withSession(session sqlx.Session) SysNoticeReadModel
	}

	customSysNoticeReadModel struct {
		*defaultSysNoticeReadModel
	}
)

// NewSysNoticeReadModel returns a model for the database table.
func NewSysNoticeReadModel(conn sqlx.SqlConn) SysNoticeReadModel {
	return &customSysNoticeReadModel{
		defaultSysNoticeReadModel: newSysNoticeReadModel(conn),
	}
}

func (m *customSysNoticeReadModel) withSession(session sqlx.Session) SysNoticeReadModel {
	return NewSysNoticeReadModel(sqlx.NewSqlConnFromSession(session))
}
