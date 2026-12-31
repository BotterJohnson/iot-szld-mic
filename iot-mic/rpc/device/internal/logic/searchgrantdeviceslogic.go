package logic

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SearchGrantDevicesLogic 处理设备授权候选项查询。
type SearchGrantDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSearchGrantDevicesLogic 绑定本次设备查找的上下文和依赖。
func NewSearchGrantDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchGrantDevicesLogic {
	return &SearchGrantDevicesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// SearchGrantDevices 在可信角色范围内查找可选设备并隐藏受限字段。
func (l *SearchGrantDevicesLogic) SearchGrantDevices(in *pb.SearchGrantDevicesRequest) (*pb.SearchGrantDevicesResponse, error) {
	if in.GetPage() < 1 || in.PageSize < 1 || in.PageSize > 100 ||
		utf8.RuneCountInString(in.Keyword) > 128 || strings.ContainsRune(in.Keyword, 0) {
		return nil, status.Error(codes.InvalidArgument, "设备查询参数错误")
	}
	reply, err := l.svcCtx.Devices.Search(l.ctx, in)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "设备查询暂不可用")
	}
	return reply, nil
}
