package platformfiles

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

var (
	categoryCode = regexp.MustCompile("^[a-z][a-z0-9_.-]{0,55}$")
	fileTicket   = regexp.MustCompile("^[a-zA-Z0-9_-]{54}$")
)

// decimal 保留历史零主键与负主键，不使用 JSON 数字传递业务编号。
func decimal(id int64) string { return strconv.FormatInt(id, 10) }

// validPage 两类搜索均限定单页记录和关键字长度。
func validPage(page, size int32, keyword string) bool {
	return page > 0 && size > 0 && size <= 100 && utf8.RuneCountInString(keyword) <= 128 && !strings.ContainsRune(keyword, 0)
}

// validCategory 要求提供显式状态、排序和名称，省略说明时清空。
func validCategory(name, description string, enabled *bool, sort *int32) bool {
	return enabled != nil && sort != nil && strings.TrimSpace(name) != "" && utf8.RuneCountInString(name) <= 100 && utf8.RuneCountInString(description) <= 500
}

// categorySaved 主键与修改目标一致时，只记录白名单内的分类字段名。
func categorySaved(ctx context.Context, path string, in *platform.FileCategorySaved, err error) (types.FileCategorySaved, error) {
	var out types.FileCategorySaved
	if err != nil {
		return out, err
	}
	if in == nil || path == "" && in.Id <= 0 || path != "" && decimal(in.Id) != path {
		return out, status.ErrUnavailable
	}
	for _, field := range in.ChangedFields {
		switch field {
		case "code", "name", "description", "sort_order", "enabled":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: in.ChangedFields})
	out.Id = decimal(in.Id)
	return out, nil
}

// target 当前请求的全局范围仅从有效会话权限取得，禁止由 HTTP 参数指定。
func target(ctx context.Context, actor int64, raw string) (*platform.PrivateFileTarget, error) {
	id, err := request.ParseID(raw)
	if err != nil {
		return nil, err
	}
	return &platform.PrivateFileTarget{ActorId: actor, Id: &id, AllUploaders: admin.Allows(ctx, "platform_file.all")}, nil
}

// metadata 校验可见范围和状态后返回摘要信息，不暴露内部存储配置或临时票据。
func metadata(in *platform.PrivateFileInfo, actor int64, all bool, expected string) (types.PrivateFileInfo, error) {
	var out types.PrivateFileInfo
	if in == nil || expected != "" && decimal(in.Id) != expected || !all && (in.UploadedBy == nil || *in.UploadedBy != actor) {
		return out, status.ErrUnavailable
	}
	switch in.Status {
	case "ready":
		if in.VerifiedAt == nil || in.DeletedAt != nil || len(in.Sha256) != 64 {
			return out, status.ErrUnavailable
		}
	case "deleted":
		if in.DeletedAt == nil {
			return out, status.ErrUnavailable
		}
	case "pending":
		if in.VerifiedAt != nil || in.DeletedAt != nil || in.Sha256 != "" {
			return out, status.ErrUnavailable
		}
	default:
		return out, status.ErrUnavailable
	}
	out = types.PrivateFileInfo{Id: decimal(in.Id), CategoryId: decimal(in.CategoryId), Name: in.Name, Size: in.Size, Mime: in.Mime, Sha256: in.Sha256, Status: in.Status, CreatedAt: in.CreatedAt, VerifiedAt: in.VerifiedAt, DeletedAt: in.DeletedAt}
	if in.UploadedBy != nil {
		out.UploadedBy = decimal(*in.UploadedBy)
	}
	return out, nil
}
