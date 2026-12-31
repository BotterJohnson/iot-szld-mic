package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ RuleModel = (*customRuleModel)(nil)

type (
	// RuleModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRuleModel.
	RuleModel interface {
		ruleModel
		withSession(session sqlx.Session) RuleModel
	}

	customRuleModel struct {
		*defaultRuleModel
	}
)

// NewRuleModel returns a model for the database table.
func NewRuleModel(conn sqlx.SqlConn) RuleModel {
	return &customRuleModel{
		defaultRuleModel: newRuleModel(conn),
	}
}

func (m *customRuleModel) withSession(session sqlx.Session) RuleModel {
	return NewRuleModel(sqlx.NewSqlConnFromSession(session))
}
