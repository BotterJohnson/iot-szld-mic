package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ KnowledgeDocumentModel = (*customKnowledgeDocumentModel)(nil)

type (
	// KnowledgeDocumentModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKnowledgeDocumentModel.
	KnowledgeDocumentModel interface {
		knowledgeDocumentModel
		withSession(session sqlx.Session) KnowledgeDocumentModel
	}

	customKnowledgeDocumentModel struct {
		*defaultKnowledgeDocumentModel
	}
)

// NewKnowledgeDocumentModel returns a model for the database table.
func NewKnowledgeDocumentModel(conn sqlx.SqlConn) KnowledgeDocumentModel {
	return &customKnowledgeDocumentModel{
		defaultKnowledgeDocumentModel: newKnowledgeDocumentModel(conn),
	}
}

func (m *customKnowledgeDocumentModel) withSession(session sqlx.Session) KnowledgeDocumentModel {
	return NewKnowledgeDocumentModel(sqlx.NewSqlConnFromSession(session))
}
