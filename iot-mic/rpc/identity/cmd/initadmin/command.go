package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
)

// account 描述待新增的账号及其最小授权范围，仅保存密码摘要。
type account struct {
	id                          int64
	username, displayName, hash string
	enabled                     bool
	roleCode, roleName          string
	pages, source, group        bool
}

// saveAccounts 负责账号事务，并在提交前执行可选的凭据持久化。
type saveAccounts func(context.Context, []account, func() error) error

// Run 在连接数据库前校验命令及密码。只向事务传递摘要，凭据写入动作仅供开发模式使用。
func Run(ctx context.Context, args []string, readSecret func() ([]byte, error), save saveAccounts) error {
	flags := flag.NewFlagSet("initadmin", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	username := flags.String("username", "", "首位管理员登录名")
	dev := flags.Bool("dev", false, "创建四个本地开发账号")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || flags.NFlag() != 1 {
		return errors.New("请指定 -username 登录名 或 -dev")
	}
	if *dev {
		return createDevAccounts(ctx, save)
	}
	if *username == "" || strings.TrimSpace(*username) != *username || !utf8.ValidString(*username) ||
		utf8.RuneCountInString(*username) > 64 || strings.ContainsAny(*username, "\x00\r\n") {
		return errors.New("登录名须为 1–64 个字符且首尾不能有空白")
	}
	first, err := readSecret()
	if err != nil {
		return errors.New("无法读取管理员密码")
	}
	defer clear(first)
	if len(first) < 12 || len(first) > 256 || !utf8.Valid(first) || len(bytes.TrimSpace(first)) == 0 {
		return errors.New("管理员密码须为 12–256 字节且不能全为空白")
	}
	second, err := readSecret()
	defer clear(second)
	if err != nil || !bytes.Equal(first, second) {
		return errors.New("密码确认失败")
	}
	hash, err := password.Hash(string(first))
	if err != nil {
		return err
	}
	admin := account{id: idgen.InitAdmin(), username: *username, displayName: "管理员", hash: hash, enabled: true,
		roleCode: "initial_admin", roleName: "首位管理员", pages: true, source: true}
	return save(ctx, []account{admin}, nil)
}
