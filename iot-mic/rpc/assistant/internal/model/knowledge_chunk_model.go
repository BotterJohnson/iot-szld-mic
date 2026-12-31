package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ KnowledgeChunkModel = (*customKnowledgeChunkModel)(nil)

type (
	// KnowledgeChunkModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKnowledgeChunkModel.
	KnowledgeChunkModel interface {
		knowledgeChunkModel
		withSession(session sqlx.Session) KnowledgeChunkModel
	}

	customKnowledgeChunkModel struct {
		*defaultKnowledgeChunkModel
	}
)

// NewKnowledgeChunkModel returns a model for the database table.
func NewKnowledgeChunkModel(conn sqlx.SqlConn) KnowledgeChunkModel {
	return &customKnowledgeChunkModel{
		defaultKnowledgeChunkModel: newKnowledgeChunkModel(conn),
	}
}

func (m *customKnowledgeChunkModel) withSession(session sqlx.Session) KnowledgeChunkModel {
	return NewKnowledgeChunkModel(sqlx.NewSqlConnFromSession(session))
}
