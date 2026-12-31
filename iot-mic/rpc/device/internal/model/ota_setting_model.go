package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ OtaSettingModel = (*customOtaSettingModel)(nil)

type (
	// OtaSettingModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOtaSettingModel.
	OtaSettingModel interface {
		otaSettingModel
		withSession(session sqlx.Session) OtaSettingModel
	}

	customOtaSettingModel struct {
		*defaultOtaSettingModel
	}
)

// NewOtaSettingModel returns a model for the database table.
func NewOtaSettingModel(conn sqlx.SqlConn) OtaSettingModel {
	return &customOtaSettingModel{
		defaultOtaSettingModel: newOtaSettingModel(conn),
	}
}

func (m *customOtaSettingModel) withSession(session sqlx.Session) OtaSettingModel {
	return NewOtaSettingModel(sqlx.NewSqlConnFromSession(session))
}
