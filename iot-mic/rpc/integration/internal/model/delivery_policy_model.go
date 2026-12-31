package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeliveryPolicyModel = (*customDeliveryPolicyModel)(nil)

type (
	// DeliveryPolicyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeliveryPolicyModel.
	DeliveryPolicyModel interface {
		deliveryPolicyModel
		withSession(session sqlx.Session) DeliveryPolicyModel
	}

	customDeliveryPolicyModel struct {
		*defaultDeliveryPolicyModel
	}
)

// NewDeliveryPolicyModel returns a model for the database table.
func NewDeliveryPolicyModel(conn sqlx.SqlConn) DeliveryPolicyModel {
	return &customDeliveryPolicyModel{
		defaultDeliveryPolicyModel: newDeliveryPolicyModel(conn),
	}
}

func (m *customDeliveryPolicyModel) withSession(session sqlx.Session) DeliveryPolicyModel {
	return NewDeliveryPolicyModel(sqlx.NewSqlConnFromSession(session))
}
