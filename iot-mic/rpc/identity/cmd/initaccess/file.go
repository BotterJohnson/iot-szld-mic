package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
)

const accountName = "m3_admin"

// credential 沿用 M2 的单个开发账号凭据结构，ID 按十进制字符串保存。
type credential struct {
	UserID   int64  `json:"userId,string"`
	Username string `json:"username"`
	Password string `json:"password"`
}

var errCredential = errors.New("本地凭据异常，请人工核对，禁止覆盖")

// LoadCredential 只接受本机私有普通文件，缺失和损坏必须区分，避免意外重建或接管账号。
func LoadCredential(path string) (*credential, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return nil, errCredential
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errCredential
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) || !isPrivate(f) {
		return nil, errCredential
	}
	var list []credential
	dec := json.NewDecoder(io.LimitReader(f, 4097))
	dec.DisallowUnknownFields()
	if dec.Decode(&list) != nil || dec.Decode(&struct{}{}) != io.EOF || len(list) != 1 || list[0].UserID <= 0 || list[0].Username != accountName || len(list[0].Password) < 12 {
		return nil, errCredential
	}
	return &list[0], nil
}

// SaveCredential 在事务提交前独占写入并落盘，任何错误只给出脱敏提示。
func SaveCredential(path string, c credential) error {
	f, err := createPrivateFile(path)
	if err != nil {
		return errCredential
	}
	err = json.NewEncoder(f).Encode([]credential{c})
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errCredential
	}
	return nil
}
