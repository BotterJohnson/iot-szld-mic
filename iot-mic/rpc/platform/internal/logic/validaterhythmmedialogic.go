package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ValidateRhythmMediaLogic 处理按文件主键核对律动分类、桶和原文校验记录请求。
type ValidateRhythmMediaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewValidateRhythmMediaLogic 绑定本次按文件主键核对律动分类、桶和原文校验记录的依赖。
func NewValidateRhythmMediaLogic(ctx context.Context, s *svc.ServiceContext) *ValidateRhythmMediaLogic {
	return &ValidateRhythmMediaLogic{ctx: ctx, svcCtx: s}
}

// ValidateRhythmMedia 按文件主键核对律动分类、桶和原文校验记录。
func (l *ValidateRhythmMediaLogic) ValidateRhythmMedia(in *pb.RhythmMediaQuery) (*pb.RhythmMediaState, error) {
	if in == nil || len(in.FileIds) == 0 {
		return nil, badDeviceFile
	}
	s := l.svcCtx
	if s.DB == nil || s.Files == nil {
		return nil, fileUnavailable
	}
	rows, err := s.DB.QueryContext(l.ctx, `SELECT NOT EXISTS(SELECT FROM unnest($1::bigint[]) item(id)
 WHERE NOT EXISTS(SELECT FROM platform.sys_file f JOIN platform.sys_file_category c ON c.id=f.category_id
 WHERE f.id=item.id AND f.bucket=$2 AND `+rhythmFilePolicy+`))`, in.FileIds, s.Files.Name())
	if err != nil {
		return nil, fileUnavailable
	}
	defer rows.Close()
	out := &pb.RhythmMediaState{}
	if !rows.Next() || rows.Scan(&out.Valid) != nil {
		return nil, fileUnavailable
	}
	return out, nil
}

// 上传分类和目录均须匹配，防止使用头像、固件或故障图片冒充律动素材。
const rhythmFilePolicy = `c.enabled AND c.code='rhythm_media' AND f.status='ready' AND f.verified_at IS NOT NULL
 AND f.object_key LIKE 'device-files/rhythm/%' AND f.size_bytes BETWEEN 1 AND 2097152
 AND f.sha256 ~ '^[a-f0-9]{64}$' AND f.mime_type IN ('image/png','image/jpeg','image/gif')`
