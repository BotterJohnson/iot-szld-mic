package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UploadPrivateFileLogic 负责上传并核验私有文件。
type UploadPrivateFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUploadPrivateFileLogic 为本次文件请求绑定服务上下文。
func NewUploadPrivateFileLogic(ctx context.Context, s *svc.ServiceContext) *UploadPrivateFileLogic {
	return &UploadPrivateFileLogic{ctx: ctx, svcCtx: s}
}

// UploadPrivateFile 上传并核验私有文件。
func (l *UploadPrivateFileLogic) UploadPrivateFile(in *pb.PrivateFileUpload) (*pb.PrivateFileInfo, error) {
	if in.GetActorId() <= 0 {
		return nil, filesDenied
	}
	if in.CategoryId == nil || !filesText(in.Name, 255, true) || strings.ContainsAny(in.Name, "/\\") || in.Name == "." || in.Name == ".." || len(in.Content) == 0 || len(in.Content) > deviceFileLimit {
		return nil, filesBad
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(in.Content))
	if !strings.EqualFold(in.Sha256, sum) {
		return nil, filesBad
	}
	s := l.svcCtx
	if s == nil || s.Files == nil || s.Files.Name() == "" {
		return nil, fileUnavailable
	}
	id := idgen.Platform()
	key := fmt.Sprintf("platform-files/private/%d/%s", id, rand.Text())
	mime := http.DetectContentType(in.Content)
	// 在对象存储请求前完成待核验记录提交，回读不符时保留该记录供核查。
	err := svc.WithTx(l.ctx, s, false, func(tx *sql.Tx) error {
		return (model.Files{Tx: tx, Bucket: s.Files.Name()}).Register(l.ctx, in, id, key, mime)
	})
	if err != nil {
		return nil, filesError(err)
	}
	// 存储按附件处理，不在 Filer 发布可执行的媒体类型。
	if err = s.Files.Put(l.ctx, key, "application/octet-stream", in.Content); err != nil {
		return nil, fileUnavailable
	}
	if _, err = verifiedBytes(l.ctx, s.Files, key, int64(len(in.Content)), sum); err != nil {
		return nil, err
	}
	target := &pb.PrivateFileTarget{ActorId: in.ActorId, Id: &id}
	// 仅对仍处于待核验状态的同一对象标记就绪。
	return filesTx(l.ctx, s, false, func(store model.Files) (*pb.PrivateFileInfo, error) { return store.Verify(l.ctx, target, key, sum) })
}
