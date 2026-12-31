package model

import (
	"cmp"
	"database/sql"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// releaseEntry 是本次可选版本的最少信息，已停用和草稿由查询排除。
type releaseEntry struct {
	id        int64
	version   string
	isDefault bool
}

// releaseNumber 保存去掉前导零的各数字段，避免把 64 字符的合法版本强转成整数。
type releaseNumber [4]string

// parseReleaseNumber 严格按 V2 允许的二至四段 ASCII 数字解析，缺少的尾段与零相同。
func parseReleaseNumber(raw string) (releaseNumber, bool) {
	var result releaseNumber
	if len(raw) > 64 {
		return result, false
	}
	parts := strings.Split(raw, ".")
	if len(parts) < 2 || len(parts) > 4 {
		return result, false
	}
	for i, part := range parts {
		if part == "" {
			return result, false
		}
		for j := range len(part) {
			if part[j] < '0' || part[j] > '9' {
				return result, false
			}
		}
		result[i] = strings.TrimLeft(part, "0")
	}
	return result, true
}

// compare 先比较有效位数，等长时逐位比较，避免 1.10 排在 1.9 之前。
func (a releaseNumber) compare(b releaseNumber) int {
	for i := range a {
		if c := cmp.Compare(len(a[i]), len(b[i])); c != 0 {
			return c
		}
		if c := strings.Compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return 0
}

// prefer 对数字等值的标签依次优先原文命中、默认版和较小主键，保持结果可重复。
func (r releaseEntry) prefer(other releaseEntry, requested string) bool {
	if r.version == requested || other.version == requested {
		return r.version == requested
	}
	if r.isDefault != other.isDefault {
		return r.isDefault
	}
	return r.id < other.id
}

// selectEntry 在已发布版本中查找不高于请求的最高版本。没有匹配时只允许使用显式默认版。
func selectEntry(rows []releaseEntry, requested string) (releaseEntry, error) {
	if len(rows) == 0 {
		return releaseEntry{}, sql.ErrNoRows
	}
	want, valid := parseReleaseNumber(requested)
	var selected, fallback *releaseEntry
	var best releaseNumber
	for i := range rows {
		r := &rows[i]
		if r.isDefault {
			fallback = r
		}
		if !valid {
			continue
		}
		n, ok := parseReleaseNumber(r.version)
		if !ok || n.compare(want) > 0 {
			continue
		}
		if c := n.compare(best); selected == nil || c > 0 || c == 0 && r.prefer(*selected, requested) {
			selected, best = r, n
		}
	}
	if fallback == nil {
		return releaseEntry{}, status.Error(codes.FailedPrecondition, "已发布目录缺少默认版本")
	}
	if selected == nil {
		selected = fallback
	}
	return *selected, nil
}
