package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ CredentialItemModel = (*customCredentialItemModel)(nil)

type (
	// CredentialItemModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCredentialItemModel.
	CredentialItemModel interface {
		credentialItemModel
		withSession(session sqlx.Session) CredentialItemModel
	}

	customCredentialItemModel struct {
		*defaultCredentialItemModel
	}
)

// NewCredentialItemModel returns a model for the database table.
func NewCredentialItemModel(conn sqlx.SqlConn) CredentialItemModel {
	return &customCredentialItemModel{
		defaultCredentialItemModel: newCredentialItemModel(conn),
	}
}

func (m *customCredentialItemModel) withSession(session sqlx.Session) CredentialItemModel {
	return NewCredentialItemModel(sqlx.NewSqlConnFromSession(session))
}
