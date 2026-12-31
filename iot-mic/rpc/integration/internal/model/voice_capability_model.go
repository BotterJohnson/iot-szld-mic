package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ VoiceCapabilityModel = (*customVoiceCapabilityModel)(nil)

type (
	// VoiceCapabilityModel is an interface to be customized, add more methods here,
	// and implement the added methods in customVoiceCapabilityModel.
	VoiceCapabilityModel interface {
		voiceCapabilityModel
		withSession(session sqlx.Session) VoiceCapabilityModel
	}

	customVoiceCapabilityModel struct {
		*defaultVoiceCapabilityModel
	}
)

// NewVoiceCapabilityModel returns a model for the database table.
func NewVoiceCapabilityModel(conn sqlx.SqlConn) VoiceCapabilityModel {
	return &customVoiceCapabilityModel{
		defaultVoiceCapabilityModel: newVoiceCapabilityModel(conn),
	}
}

func (m *customVoiceCapabilityModel) withSession(session sqlx.Session) VoiceCapabilityModel {
	return NewVoiceCapabilityModel(sqlx.NewSqlConnFromSession(session))
}
