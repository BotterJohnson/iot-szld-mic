package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
)

// localPasswordVerifier 使用本地账号和 Argon2id 核验身份，不读取授权或生成会话。
type localPasswordVerifier struct {
	users svc.WebUsers
}

// Verify 即使账号不存在也执行相同成本的口令校验。摘要仅在本次本地核验与复查中使用。
func (v localPasswordVerifier) Verify(ctx context.Context, username, secret string) (svc.IdentityProof, error) {
	var proof svc.IdentityProof
	id, hash, err := v.users.Credentials(ctx, username)
	if err == nil {
		proof.LocalUserID = &id
	} else if !errors.Is(err, sql.ErrNoRows) {
		return proof, err
	}
	if !password.Verify(hash, secret) || proof.LocalUserID == nil {
		return proof, nil
	}
	// 持有账号行共享锁复核启用状态与摘要，阻止已经重置或停用的凭据签发新会话。
	proof.WithCurrent = func(issue func() error) error {
		return v.users.WithCurrentCredentials(ctx, id, hash, issue)
	}
	return proof, nil
}
