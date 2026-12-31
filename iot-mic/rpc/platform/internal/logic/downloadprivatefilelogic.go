package logic

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// DownloadPrivateFileLogic 负责校验链接并回读私有文件。
type DownloadPrivateFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewDownloadPrivateFileLogic 为本次文件请求绑定服务上下文。
func NewDownloadPrivateFileLogic(ctx context.Context, s *svc.ServiceContext) *DownloadPrivateFileLogic {
	return &DownloadPrivateFileLogic{ctx: ctx, svcCtx: s}
}

// DownloadPrivateFile 校验链接并回读私有文件。
func (l *DownloadPrivateFileLogic) DownloadPrivateFile(in *pb.PrivateFileDownload) (*pb.PrivateFileContent, error) {
	if in.GetActorId() <= 0 {
		return nil, filesDenied
	}
	if in.Id == nil {
		return nil, filesBad
	}
	if err := filesCheck(in.ActorId, *in.Id, in.Ticket, time.Now().Unix()); err != nil {
		return nil, err
	}
	target := &pb.PrivateFileTarget{ActorId: in.ActorId, Id: in.Id, AllUploaders: in.AllUploaders}
	obj, err := filesObject(l.ctx, l.svcCtx, target, true)
	if err != nil {
		return nil, err
	}
	data, err := verifiedBytes(l.ctx, l.svcCtx.Files, obj.Key, obj.Info.Size, obj.Info.Sha256)
	if err != nil {
		return nil, err
	}
	// 对象回读期间可能发生停用、删除或过期，不在存储请求期间持有数据库锁。
	current, err := filesObject(l.ctx, l.svcCtx, target, true)
	if err != nil {
		return nil, err
	}
	if current.Key != obj.Key || current.Info.Size != obj.Info.Size || current.Info.Sha256 != obj.Info.Sha256 {
		return nil, filesConflict
	}
	if err = filesCheck(in.ActorId, *in.Id, in.Ticket, time.Now().Unix()); err != nil {
		return nil, err
	}
	return &pb.PrivateFileContent{Content: data, Mime: obj.Info.Mime, Name: obj.Info.Name, Sha256: obj.Info.Sha256}, nil
}
