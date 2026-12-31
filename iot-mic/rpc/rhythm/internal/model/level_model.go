package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LevelModel = (*customLevelModel)(nil)

type (
	// LevelModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLevelModel.
	LevelModel interface {
		levelModel
		withSession(session sqlx.Session) LevelModel
	}

	customLevelModel struct {
		*defaultLevelModel
	}
)

// NewLevelModel returns a model for the database table.
func NewLevelModel(conn sqlx.SqlConn) LevelModel {
	return &customLevelModel{
		defaultLevelModel: newLevelModel(conn),
	}
}

func (m *customLevelModel) withSession(session sqlx.Session) LevelModel {
	return NewLevelModel(sqlx.NewSqlConnFromSession(session))
}
