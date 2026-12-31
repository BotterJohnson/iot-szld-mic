package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ValidateRhythmReferencesLogic 处理核对律动目录的全部型号与能力引用请求。
type ValidateRhythmReferencesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewValidateRhythmReferencesLogic 绑定本次核对律动目录的全部型号与能力引用的依赖。
func NewValidateRhythmReferencesLogic(ctx context.Context, s *svc.ServiceContext) *ValidateRhythmReferencesLogic {
	return &ValidateRhythmReferencesLogic{ctx: ctx, svcCtx: s}
}

// ValidateRhythmReferences 核对律动目录的全部型号与能力引用。
func (l *ValidateRhythmReferencesLogic) ValidateRhythmReferences(in *pb.RhythmReferences) (*pb.RhythmReferenceState, error) {
	if in == nil {
		return nil, opsBad
	}
	if l.svcCtx.Catalog.DB == nil {
		return nil, opsUnavailable
	}
	valid, err := l.svcCtx.Catalog.ValidateRhythmReferences(l.ctx, in.ModelIds, in.Capabilities)
	if err != nil {
		return nil, opsError(err)
	}
	return &pb.RhythmReferenceState{Valid: valid}, nil
}
