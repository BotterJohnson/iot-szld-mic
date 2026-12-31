package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/internal/gatewayauth"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReadOtaFileLogic 处理为已核准的通信网关提供目标固件请求。
type ReadOtaFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReadOtaFileLogic 绑定本次为已核准的通信网关提供目标固件的依赖。
func NewReadOtaFileLogic(ctx context.Context, s *svc.ServiceContext) *ReadOtaFileLogic {
	return &ReadOtaFileLogic{ctx: ctx, svcCtx: s}
}

// ReadOtaFile 为已核准的通信网关提供目标固件。
func (l *ReadOtaFileLogic) ReadOtaFile(in *pb.OtaFileRequest) (*pb.OtaFileContent, error) {
	if !gatewayauth.TrustedGateway(l.ctx) {
		return nil, status.Error(codes.Unauthenticated, "网关身份无效")
	}
	if in == nil {
		return nil, badDeviceFile
	}
	data, _, sum, err := readDeviceFile(l.ctx, l.svcCtx, in.FileId, in)
	if err != nil {
		return nil, err
	}
	return &pb.OtaFileContent{Content: data, Sha256: sum}, nil
}
