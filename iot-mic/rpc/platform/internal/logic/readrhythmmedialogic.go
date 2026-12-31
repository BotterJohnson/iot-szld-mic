package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ReadRhythmMediaLogic 处理只读取私有律动媒体并重新核验内容请求。
type ReadRhythmMediaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReadRhythmMediaLogic 绑定本次只读取私有律动媒体并重新核验内容的依赖。
func NewReadRhythmMediaLogic(ctx context.Context, s *svc.ServiceContext) *ReadRhythmMediaLogic {
	return &ReadRhythmMediaLogic{ctx: ctx, svcCtx: s}
}

// ReadRhythmMedia 只读取私有律动媒体并重新核验内容。
func (l *ReadRhythmMediaLogic) ReadRhythmMedia(in *pb.RhythmMediaTarget) (*pb.RhythmMediaContent, error) {
	if in == nil || in.FileId == nil {
		return nil, badDeviceFile
	}
	s := l.svcCtx
	if s.DB == nil || s.Files == nil {
		return nil, fileUnavailable
	}
	rows, err := s.DB.QueryContext(l.ctx, `SELECT f.object_key,f.size_bytes,f.sha256,f.mime_type FROM platform.sys_file f
 JOIN platform.sys_file_category c ON c.id=f.category_id WHERE f.id=$1 AND f.bucket=$2 AND `+rhythmFilePolicy, *in.FileId, s.Files.Name())
	if err != nil {
		return nil, fileUnavailable
	}
	defer rows.Close()
	data, mime, _, err := deliverPrivateFile(l.ctx, s, rows)
	if err != nil {
		return nil, err
	}
	return &pb.RhythmMediaContent{Content: data, Mime: mime}, nil
}
