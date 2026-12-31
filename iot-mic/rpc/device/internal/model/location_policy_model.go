package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LocationPolicyModel = (*customLocationPolicyModel)(nil)

type (
	// LocationPolicyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLocationPolicyModel.
	LocationPolicyModel interface {
		locationPolicyModel
		withSession(session sqlx.Session) LocationPolicyModel
	}

	customLocationPolicyModel struct {
		*defaultLocationPolicyModel
	}
)

// NewLocationPolicyModel returns a model for the database table.
func NewLocationPolicyModel(conn sqlx.SqlConn) LocationPolicyModel {
	return &customLocationPolicyModel{
		defaultLocationPolicyModel: newLocationPolicyModel(conn),
	}
}

func (m *customLocationPolicyModel) withSession(session sqlx.Session) LocationPolicyModel {
	return NewLocationPolicyModel(sqlx.NewSqlConnFromSession(session))
}
