package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ LocationSettingModel = (*customLocationSettingModel)(nil)

type (
	// LocationSettingModel is an interface to be customized, add more methods here,
	// and implement the added methods in customLocationSettingModel.
	LocationSettingModel interface {
		locationSettingModel
		withSession(session sqlx.Session) LocationSettingModel
	}

	customLocationSettingModel struct {
		*defaultLocationSettingModel
	}
)

// NewLocationSettingModel returns a model for the database table.
func NewLocationSettingModel(conn sqlx.SqlConn) LocationSettingModel {
	return &customLocationSettingModel{
		defaultLocationSettingModel: newLocationSettingModel(conn),
	}
}

func (m *customLocationSettingModel) withSession(session sqlx.Session) LocationSettingModel {
	return NewLocationSettingModel(sqlx.NewSqlConnFromSession(session))
}
