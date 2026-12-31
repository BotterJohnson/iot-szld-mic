package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// GetRhythmCatalogLogic 处理生成设备当前可用的律动目录请求。
type GetRhythmCatalogLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetRhythmCatalogLogic 绑定本次生成设备当前可用的律动目录的依赖。
func NewGetRhythmCatalogLogic(ctx context.Context, s *svc.ServiceContext) *GetRhythmCatalogLogic {
	return &GetRhythmCatalogLogic{ctx: ctx, svcCtx: s}
}

// GetRhythmCatalog 生成设备当前可用的律动目录。
func (l *GetRhythmCatalogLogic) GetRhythmCatalog(in *pb.RhythmCatalogQuery) (*pb.RhythmCatalog, error) {
	p, err := rhythmProfile(l.ctx, l.svcCtx, in.GetAccess())
	if err != nil {
		return nil, err
	}
	// 目录与选版使用同一快照，缓存不可用时从已发布数据读取。
	return releaseTx(l.ctx, l.svcCtx, true, func(tx *sql.Tx) (*pb.RhythmCatalog, error) {
		return catalogForDevice(l.ctx, tx, l.svcCtx.Cache, p, in.DataVersion)
	})
}
