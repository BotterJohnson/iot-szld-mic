package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// privateFilesStub 用受控下游核对真实身份、作用范围和签发链接。
type privateFilesStub struct {
	auditStub
	actor int64
	broad bool
	calls int
}

// privateFileSample 返回用以核对大主键与状态的合成元数据。
func privateFileSample() *platform.PrivateFileInfo {
	actor, ts := int64(12), time.Now().Unix()
	return &platform.PrivateFileInfo{Id: 9007199254740993, CategoryId: 0, Name: "SECRET_FILE", Mime: "text/plain", Size: 3, Sha256: fmt.Sprintf("%x", sha256.Sum256([]byte("abc"))), Status: "ready", UploadedBy: &actor, CreatedAt: ts, VerifiedAt: &ts}
}

// ListFileCategories 检查分页默认值和显式停用条件。
func (p *privateFilesStub) ListFileCategories(_ context.Context, in *platform.FileCategoryFilter, _ ...grpc.CallOption) (*platform.FileCategoryList, error) {
	if in.Page != 1 || in.PageSize != 20 || in.Enabled == nil || *in.Enabled {
		return nil, status.Error(codes.InvalidArgument, "参数错误")
	}
	return &platform.FileCategoryList{Total: 1, Items: []*platform.FileCategoryInfo{{Id: 0, Code: "test", Name: "测试"}}}, nil
}

// CreateFileCategory 要求显式传入零值与停用状态。
func (p *privateFilesStub) CreateFileCategory(_ context.Context, in *platform.NewFileCategory, _ ...grpc.CallOption) (*platform.FileCategorySaved, error) {
	p.actor = in.ActorId
	if in.Enabled == nil || *in.Enabled || in.SortOrder == nil || *in.SortOrder != 0 {
		return nil, status.Error(codes.InvalidArgument, "缺少字段")
	}
	return &platform.FileCategorySaved{Id: 9007199254740993, ChangedFields: []string{"code", "enabled"}}, nil
}

// UpdateFileCategory 返回历史分类主键。
func (p *privateFilesStub) UpdateFileCategory(_ context.Context, in *platform.EditFileCategory, _ ...grpc.CallOption) (*platform.FileCategorySaved, error) {
	return &platform.FileCategorySaved{Id: *in.Id, ChangedFields: []string{"name"}}, nil
}

// ListPrivateFiles 记录读取范围。
func (p *privateFilesStub) ListPrivateFiles(_ context.Context, in *platform.PrivateFileFilter, _ ...grpc.CallOption) (*platform.PrivateFileList, error) {
	p.actor, p.broad = in.ActorId, in.AllUploaders
	if in.CategoryId == nil || *in.CategoryId != 0 {
		return nil, status.Error(codes.InvalidArgument, "分类错误")
	}
	return &platform.PrivateFileList{Total: 1, Items: []*platform.PrivateFileInfo{privateFileSample()}}, nil
}

// UploadPrivateFile 只记录经校验的上传请求。
func (p *privateFilesStub) UploadPrivateFile(_ context.Context, in *platform.PrivateFileUpload, _ ...grpc.CallOption) (*platform.PrivateFileInfo, error) {
	p.actor = in.ActorId
	p.calls++
	if string(in.Content) != "abc" || in.CategoryId == nil || *in.CategoryId != 0 {
		return nil, status.Error(codes.InvalidArgument, "文件错误")
	}
	return privateFileSample(), nil
}

// GetPrivateFile 按当前人员授权读取元数据。
func (p *privateFilesStub) GetPrivateFile(_ context.Context, in *platform.PrivateFileTarget, _ ...grpc.CallOption) (*platform.PrivateFileInfo, error) {
	p.actor, p.broad = in.ActorId, in.AllUploaders
	return privateFileSample(), nil
}

// IssuePrivateFileLink 返回合成票据供回调测试。
func (p *privateFilesStub) IssuePrivateFileLink(_ context.Context, in *platform.PrivateFileTarget, _ ...grpc.CallOption) (*platform.PrivateFileLink, error) {
	p.actor, p.broad = in.ActorId, in.AllUploaders
	return &platform.PrivateFileLink{Ticket: strings.Repeat("A", 54), ExpiresAt: time.Now().Unix() + 300}, nil
}

// DownloadPrivateFile 只允许当前用户使用有效票据。
func (p *privateFilesStub) DownloadPrivateFile(_ context.Context, in *platform.PrivateFileDownload, _ ...grpc.CallOption) (*platform.PrivateFileContent, error) {
	p.actor, p.broad = in.ActorId, in.AllUploaders
	if p.actor != 12 || in.Ticket != strings.Repeat("A", 54) {
		return nil, status.Error(codes.PermissionDenied, "SECRET_EXPIRED")
	}
	v := privateFileSample()
	return &platform.PrivateFileContent{Content: []byte("abc"), Name: v.Name, Mime: v.Mime, Sha256: v.Sha256}, nil
}

// DeletePrivateFile 校验删除范围并回显删除时间。
func (p *privateFilesStub) DeletePrivateFile(_ context.Context, in *platform.PrivateFileTarget, _ ...grpc.CallOption) (*platform.PrivateFileInfo, error) {
	p.actor, p.broad = in.ActorId, in.AllUploaders
	v := privateFileSample()
	v.Status = "deleted"
	v.DeletedAt = &v.CreatedAt
	return v, nil
}

// TestPlatformPrivateFiles 通过正式路由检查分权、主体、主键、链接和审计脱敏。
func TestPlatformPrivateFiles(t *testing.T) {
	p := &identity.Profile{UserId: 12, Permissions: []string{"platform_file.all"}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	files := &privateFilesStub{}
	// 替换下游服务，保留鉴权中间件和路由模板日志。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Platform: files}
	}))
	logs := captureLogs(t)
	// 只检查状态和脱敏后的业务结果，失败不转储响应。
	call := func(method, path, body string, want int) string {
		t.Helper()
		got := adminRequest(app, method, "/api/v1/platform/"+path, body)
		if got.Code != want {
			t.Fatalf("%s 状态为 %d，预期 %d", method, got.Code, want)
		}
		return got.Body.String()
	}
	const target = "files/9007199254740993"
	const cat = `{"code":"test","name":"测试","sortOrder":0,"enabled":false}`
	call("GET", target, "", 403)
	p.Permissions = []string{"platform_file.category"}
	call("POST", "file-categories", `{"code":"test","name":"测试"}`, 400)
	call("POST", "file-categories", cat, 200)
	if files.actor != 12 || len(files.records) == 0 || files.records[len(files.records)-1].GetResourceId() != 9007199254740993 {
		t.Fatal("审计目标或操作者有误")
	}
	call("PUT", "file-categories/0", `{"name":"测试","sortOrder":0,"enabled":true}`, 200)
	p.Permissions = []string{"platform_file.read"}
	call("GET", "file-categories?enabled=false", "", 200)
	call("GET", "files?categoryId=0&allUploaders=true", "", 400)
	if body := call("GET", "files?categoryId=0", "", 200); files.broad || !strings.Contains(body, `"id":"9007199254740993"`) {
		t.Fatal("普通文件范围错误")
	}
	p.Permissions = append(p.Permissions, "platform_file.all")
	call("GET", target, "", 200)
	if !files.broad {
		t.Fatal("额外范围未传入")
	}
	call("POST", target+"/link", "{}", 403)
	call("DELETE", target, "", 403)
	p.Permissions = []string{"platform_file.upload"}
	upload := fmt.Sprintf(`{"categoryId":"0","name":"SECRET_FILE","contentBase64":"YWJj","sha256":"%s"}`, privateFileSample().Sha256)
	call("POST", "files", strings.Replace(upload, "YWJj", "bad!", 1), 400)
	call("POST", "files", strings.Replace(upload, "YWJj", "YWJk", 1), 400)
	call("POST", "files", upload, 200)
	if files.calls != 1 || files.actor != 12 {
		t.Fatal("上传校验或授权错误")
	}
	p.Permissions = []string{"platform_file.download"}
	call("POST", target+"/link", `{"allUploaders":true}`, 400)
	ticket := strings.Repeat("A", 54)
	if body := call("POST", target+"/link", "{}", 200); !strings.Contains(body, "/api/v1/platform/"+target+"/content/"+ticket) || files.broad {
		t.Fatal("链接格式或范围错误")
	}
	path := target + "/content/" + ticket
	if body := call("GET", path, "", 200); !strings.Contains(body, "YWJj") {
		t.Fatal("缺少文件原文")
	}
	p.UserId = 13
	call("GET", path, "", 403)
	p.UserId = 12
	p.Permissions = []string{"platform_file.delete"}
	call("GET", path, "", 403)
	if body := call("DELETE", target, "", 200); !strings.Contains(body, `"deletedAt"`) {
		t.Fatal("删除时间缺失")
	}
	for _, secret := range []string{ticket, "SECRET_FILE", "SECRET_EXPIRED", "YWJj"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("日志泄露")
		}
	}
}
