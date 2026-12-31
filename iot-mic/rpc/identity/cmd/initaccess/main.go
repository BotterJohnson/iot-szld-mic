// Command initaccess 在已有 M2 的本地 V2 开发库初始化独立权限管理账号。
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
)

const filePath = "../.local/m3-accounts.json"

// main 只返回脱敏结果，不向终端输出原始数据库错误或凭据。
func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "请从 iot-mic 无参数运行 initaccess")
		os.Exit(1)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("本地权限账号和授权已核对")
}

// run 先核验本地目录，再在单个事务中初始化。提交结果未知时保留凭据，避免错误重建。
func run() error {
	dir, err := os.Lstat("../.local")
	if err != nil || !dir.IsDir() || dir.Mode()&os.ModeSymlink != 0 {
		return errCredential
	}
	prior, err := LoadCredential(filePath)
	if err != nil {
		return err
	}
	db, err := localdev.OpenDB()
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("无法连接本地开发库")
	}
	defer tx.Rollback()
	c, err := Initialize(ctx, tx, prior)
	if err != nil {
		return errMismatch
	}
	if prior != nil {
		return nil
	}
	if err := SaveCredential(filePath, c); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交状态未确认，请核对开发库与本地凭据，勿直接重建")
	}
	return nil
}
