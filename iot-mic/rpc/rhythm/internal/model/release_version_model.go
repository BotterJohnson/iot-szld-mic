package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ReleaseVersionModel = (*customReleaseVersionModel)(nil)

type (
	// ReleaseVersionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customReleaseVersionModel.
	ReleaseVersionModel interface {
		releaseVersionModel
		withSession(session sqlx.Session) ReleaseVersionModel
	}

	customReleaseVersionModel struct {
		*defaultReleaseVersionModel
	}
)

// NewReleaseVersionModel returns a model for the database table.
func NewReleaseVersionModel(conn sqlx.SqlConn) ReleaseVersionModel {
	return &customReleaseVersionModel{
		defaultReleaseVersionModel: newReleaseVersionModel(conn),
	}
}

func (m *customReleaseVersionModel) withSession(session sqlx.Session) ReleaseVersionModel {
	return NewReleaseVersionModel(sqlx.NewSqlConnFromSession(session))
}
