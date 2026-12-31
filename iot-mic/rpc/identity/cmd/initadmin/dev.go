package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
)

// credential 是本地联调凭据，用户 ID 用十进制字符串保存。
type credential struct {
	UserID   int64  `json:"userId,string"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// createDevAccounts 只有普通用户通过专属组获得登录记录只读权，来源网络限管理员。
func createDevAccounts(ctx context.Context, save saveAccounts) error {
	users := []account{
		{username: "m2_admin", displayName: "联调管理员", enabled: true, roleCode: "m2_admin", roleName: "联调管理员", pages: true, source: true},
		{username: "m2_user", displayName: "普通用户", enabled: true, roleCode: "m2_reader", roleName: "登录记录查看", pages: true, group: true},
		{username: "m2_restricted", displayName: "受限用户", enabled: true, roleCode: "m2_account", roleName: "个人主页查看"},
		{username: "m2_disabled", displayName: "停用用户"},
	}
	creds := make([]credential, len(users))
	for i := range users {
		user := &users[i]
		user.id = idgen.InitAdmin()
		creds[i] = credential{user.id, user.username, rand.Text()}
		hash, err := password.Hash(creds[i].Password)
		if err != nil {
			return err
		}
		user.hash = hash
	}
	// 仅在全部插入成功后写入文件，写入失败时事务回滚。
	return save(ctx, users, func() error {
		return writeCredentials(creds)
	})
}

// writeCredentials 固定到开发仓库忽略目录，拒绝链接或已存在文件，写完并落盘才允许提交。
func writeCredentials(creds []credential) error {
	const dir = "../.local"
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return errors.New("无法创建本地凭据目录")
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("本地凭据目录无效")
	}
	f, err := createPrivateFile(dir + "/m2-accounts.json")
	if err != nil {
		return errors.New("无法独占创建 .local/m2-accounts.json，请检查权限及文件是否已存在")
	}
	err = json.NewEncoder(f).Encode(creds)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errors.New("本地凭据未能完整保存，请检查 .local/m2-accounts.json")
	}
	return nil
}
