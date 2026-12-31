package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ RuleDeviceModel = (*customRuleDeviceModel)(nil)

type (
	// RuleDeviceModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRuleDeviceModel.
	RuleDeviceModel interface {
		ruleDeviceModel
		withSession(session sqlx.Session) RuleDeviceModel
	}

	customRuleDeviceModel struct {
		*defaultRuleDeviceModel
	}
)

// NewRuleDeviceModel returns a model for the database table.
func NewRuleDeviceModel(conn sqlx.SqlConn) RuleDeviceModel {
	return &customRuleDeviceModel{
		defaultRuleDeviceModel: newRuleDeviceModel(conn),
	}
}

func (m *customRuleDeviceModel) withSession(session sqlx.Session) RuleDeviceModel {
	return NewRuleDeviceModel(sqlx.NewSqlConnFromSession(session))
}
