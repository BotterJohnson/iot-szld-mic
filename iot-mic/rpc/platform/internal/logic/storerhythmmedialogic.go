package logic

import (
	"context"

	"bytes"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"image"
	_ "image/gif"
	"strings"
	"unicode"
	"unicode/utf8"
)

// StoreRhythmMediaLogic 处理核验并保存律动图标、背景和动画请求。
type StoreRhythmMediaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewStoreRhythmMediaLogic 绑定本次核验并保存律动图标、背景和动画的依赖。
func NewStoreRhythmMediaLogic(ctx context.Context, s *svc.ServiceContext) *StoreRhythmMediaLogic {
	return &StoreRhythmMediaLogic{ctx: ctx, svcCtx: s}
}

// StoreRhythmMedia 核验并保存律动图标、背景和动画。
func (l *StoreRhythmMediaLogic) StoreRhythmMedia(in *pb.RhythmMediaUpload) (*pb.StoredDeviceFile, error) {
	if in.GetActorId() <= 0 || len(in.Content) == 0 || len(in.Content) > deviceFileLimit || strings.TrimSpace(in.Name) == "" || !utf8.ValidString(in.Name) || utf8.RuneCountInString(in.Name) > 255 || strings.ContainsAny(in.Name, "/\\") || strings.IndexFunc(in.Name, unicode.IsControl) >= 0 {
		return nil, badDeviceFile
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(in.Content))
	if err != nil || (format != "png" && format != "jpeg" && format != "gif") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 16000000 {
		return nil, badDeviceFile
	}
	// 只解码首帧验证图片，避免在服务端展开整段动画。
	if _, _, err = image.Decode(bytes.NewReader(in.Content)); err != nil {
		return nil, badDeviceFile
	}
	if l.svcCtx.DB == nil || l.svcCtx.Files == nil {
		return nil, fileUnavailable
	}
	file := &pb.StoreDeviceFileRequest{ActorId: in.ActorId, Purpose: "rhythm", Name: in.Name, Content: in.Content}
	return persistPrivateFile(l.ctx, l.svcCtx, file, "image/"+format, "rhythm_media", "律动媒体")
}
