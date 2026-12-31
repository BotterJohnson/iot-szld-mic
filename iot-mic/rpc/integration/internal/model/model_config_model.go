package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ModelConfigModel = (*customModelConfigModel)(nil)

type (
	// ModelConfigModel is an interface to be customized, add more methods here,
	// and implement the added methods in customModelConfigModel.
	ModelConfigModel interface {
		modelConfigModel
		withSession(session sqlx.Session) ModelConfigModel
	}

	customModelConfigModel struct {
		*defaultModelConfigModel
	}
)

// NewModelConfigModel returns a model for the database table.
func NewModelConfigModel(conn sqlx.SqlConn) ModelConfigModel {
	return &customModelConfigModel{
		defaultModelConfigModel: newModelConfigModel(conn),
	}
}

func (m *customModelConfigModel) withSession(session sqlx.Session) ModelConfigModel {
	return NewModelConfigModel(sqlx.NewSqlConnFromSession(session))
}
