//go:build integration

package logic

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLocalPrivateFiles 事务内验证分类、归属、核验失败、链接失效、重复删除和跨用途边界。
func TestLocalPrivateFiles(t *testing.T) {
	t.Chdir("../../../..")
	t.Setenv("IOT_PLATFORM_FILE_LINK_KEY", "")
	ctx := t.Context()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法连接本地开发库")
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启测试事务")
	}
	// 回滚所有合成数据。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("回滚失败")
		}
	}()
	var dbName string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&dbName) != nil || dbName != "iot_szld_v2" {
		t.Fatal("错误的开发库")
	}
	b := &deviceTestBucket{tx: tx, t: t}
	s := &svc.ServiceContext{DB: tx, Files: b}
	enabled, order, actor := true, int32(0), idgen.Platform()
	code := "doc_" + strings.ToLower(rand.Text())
	c := &pb.NewFileCategory{ActorId: actor, Code: code, Name: code, SortOrder: &order, Enabled: &enabled}
	create := NewCreateFileCategoryLogic(ctx, s)
	cat, err := create.CreateFileCategory(c)
	if err != nil || cat.GetId() <= 0 {
		t.Fatal("分类创建失败", err)
	}
	if _, err = create.CreateFileCategory(c); status.Code(err) != codes.AlreadyExists {
		t.Fatal("分类编码没有去重", err)
	}
	categories, err := NewListFileCategoriesLogic(ctx, s).ListFileCategories(&pb.FileCategoryFilter{ActorId: actor, Page: 1, PageSize: 1, Enabled: &enabled, Keyword: code})
	if err != nil || categories.Total != 1 || len(categories.Items) != 1 || categories.Items[0].Code != code {
		t.Fatal("分类列表错误", err)
	}
	upload := NewUploadPrivateFileLogic(ctx, s)
	content := []byte("sample")
	in := &pb.PrivateFileUpload{ActorId: actor, CategoryId: &cat.Id, Name: "sample.txt", Content: content, Sha256: strings.Repeat("0", 64)}
	if _, err = upload.UploadPrivateFile(in); status.Code(err) != codes.InvalidArgument || b.key != "" {
		t.Fatal("摘要错误仍写入存储")
	}
	in.Sha256 = fmt.Sprintf("%x", sha256.Sum256(content))
	b.corrupt = true
	if _, err = upload.UploadPrivateFile(in); status.Code(err) != codes.Unavailable {
		t.Fatal("回读损坏仍发布", err)
	}
	b.assertPending(ctx, b.key)
	list := NewListPrivateFilesLogic(ctx, s)
	filter := &pb.PrivateFileFilter{ActorId: actor, Page: 1, PageSize: 2, CategoryId: &cat.Id, Status: "pending"}
	pending, err := list.ListPrivateFiles(filter)
	if err != nil || pending.Total != 1 || len(pending.Items) != 1 || pending.Items[0].VerifiedAt != nil {
		t.Fatal("未保留核验失败记录", err)
	}
	issue := NewIssuePrivateFileLinkLogic(ctx, s)
	target := &pb.PrivateFileTarget{ActorId: actor, Id: &pending.Items[0].Id}
	if _, err = issue.IssuePrivateFileLink(target); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("未核验就发放链接")
	}
	b.corrupt = false
	file, err := upload.UploadPrivateFile(in)
	if err != nil || file.Status != "ready" || file.Sha256 != in.Sha256 || file.VerifiedAt == nil || !strings.HasPrefix(b.key, "platform-files/private/") {
		t.Fatal("有效文件未发布", err)
	}
	target.Id = &file.Id
	other := &pb.PrivateFileTarget{ActorId: actor + 1, Id: &file.Id}
	get := NewGetPrivateFileLogic(ctx, s)
	remove := NewDeletePrivateFileLogic(ctx, s)
	if _, err = get.GetPrivateFile(other); status.Code(err) != codes.NotFound {
		t.Fatal("越权查看")
	}
	if _, err = issue.IssuePrivateFileLink(other); status.Code(err) != codes.NotFound {
		t.Fatal("越权签发")
	}
	if _, err = remove.DeletePrivateFile(other); status.Code(err) != codes.NotFound {
		t.Fatal("越权删除")
	}
	filter.ActorId = other.ActorId
	filter.Status = ""
	files, err := list.ListPrivateFiles(filter)
	if err != nil || files.Total != 0 {
		t.Fatal("越权列表")
	}
	filter.AllUploaders = true
	files, err = list.ListPrivateFiles(filter)
	if err != nil || files.Total != 2 {
		t.Fatal("具备全局文件范围后列表仍缺失", err)
	}
	link, err := issue.IssuePrivateFileLink(target)
	if err != nil || link.Ticket == "" {
		t.Fatal("无法签发短时链接", err)
	}
	read := NewDownloadPrivateFileLogic(ctx, s)
	req := &pb.PrivateFileDownload{ActorId: other.ActorId, AllUploaders: true, Id: &file.Id, Ticket: link.Ticket}
	if _, err = read.DownloadPrivateFile(req); status.Code(err) != codes.PermissionDenied {
		t.Fatal("链接未绑定用户")
	}
	req.ActorId = actor
	req.AllUploaders = false
	data, err := read.DownloadPrivateFile(req)
	if err != nil || !bytes.Equal(data.Content, content) || data.Sha256 != in.Sha256 {
		t.Fatal("授权读取失败", err)
	}
	b.corrupt = true
	if _, err = read.DownloadPrivateFile(req); status.Code(err) != codes.Unavailable {
		t.Fatal("下载未复核摘要")
	}
	b.corrupt = false
	update := NewUpdateFileCategoryLogic(ctx, s)
	edit := &pb.EditFileCategory{ActorId: actor, Id: &cat.Id, Name: code, Enabled: &enabled, SortOrder: &order}
	enabled = false
	saved, err := update.UpdateFileCategory(edit)
	if err != nil || len(saved.ChangedFields) != 1 || saved.ChangedFields[0] != "enabled" {
		t.Fatal("停用分类审计异常", err)
	}
	if _, err = read.DownloadPrivateFile(req); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("分类停用后仍可读取")
	}
	if _, err = upload.UploadPrivateFile(in); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("分类停用后仍可上传")
	}
	enabled = true
	if _, err = update.UpdateFileCategory(edit); err != nil {
		t.Fatal("重新启用分类失败")
	}
	deleted, err := remove.DeletePrivateFile(target)
	if err != nil || deleted.DeletedAt == nil || deleted.Status != "deleted" {
		t.Fatal("删除失败", err)
	}
	if again, err := remove.DeletePrivateFile(target); err != nil || again.GetDeletedAt() != deleted.GetDeletedAt() {
		t.Fatal("重复删除改写原时间")
	}
	if info, err := get.GetPrivateFile(target); err != nil || info.Status != "deleted" || info.Sha256 != file.Sha256 {
		t.Fatal("删除后元数据不可核查")
	}
	if _, err = read.DownloadPrivateFile(req); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("删除后原链接仍然有效")
	}
	fault, err := NewStoreDeviceFileLogic(ctx, s).StoreDeviceFile(&pb.StoreDeviceFileRequest{ActorId: actor, Name: "pic.png", Purpose: "fault", Content: avatarPNG(t, 2, 2)})
	if err != nil {
		t.Fatal("构造专用文件失败", err)
	}
	target.AllUploaders = true
	target.Id = &fault.Id
	if _, err = get.GetPrivateFile(target); status.Code(err) != codes.NotFound {
		t.Fatal("故障附件不应通过通用入口访问")
	}
	if _, err = remove.DeletePrivateFile(target); status.Code(err) != codes.NotFound {
		t.Fatal("通用入口误删故障附件")
	}
}
