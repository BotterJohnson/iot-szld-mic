// Command initadmin 在本机开发库创建首管或独立联调账号。
package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/term"
)

// main 从终端无回显读取首管密码，标准输出和错误信息均不包含口令。
func main() {
	prompt := "请输入首管密码（12–256 字节）："
	// 每次读取一行，第二次输入用于确认。
	read := func() ([]byte, error) {
		fmt.Fprint(os.Stderr, prompt)
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		prompt = "请再次输入密码："
		return value, err
	}
	if err := Run(context.Background(), os.Args[1:], read, saveLocalAccounts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("本地账号初始化成功")
}
