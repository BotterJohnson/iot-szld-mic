package logic

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListDevicesLogic 处理设备中心列表查询。
type ListDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListDevicesLogic 绑定列表请求的上下文及设备依赖。
func NewListDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDevicesLogic {
	return &ListDevicesLogic{ctx: ctx, svcCtx: svcCtx}
}

// ListDevices 校验分页和检索词，将身份服务核验后的角色范围原样交给查询层。
func (l *ListDevicesLogic) ListDevices(in *pb.ListDevicesRequest) (*pb.ListDevicesResponse, error) {
	if in.GetPage() < 1 || in.PageSize < 1 || in.PageSize > 100 ||
		!utf8.ValidString(in.Keyword) || utf8.RuneCountInString(in.Keyword) > 128 || strings.ContainsRune(in.Keyword, 0) {
		return nil, status.Error(codes.InvalidArgument, "设备查询参数错误")
	}
	page, err := l.svcCtx.Devices.List(l.ctx, in)
	if err != nil {
		return nil, deviceQueryError(err)
	}
	return page, nil
}

// deviceQueryError 为设备列表和详情保留取消与超时语义，仅返回固定状态和提示。
func deviceQueryError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "设备不存在")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "设备查询超时")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "设备查询已取消")
	default:
		return status.Error(codes.Unavailable, "设备查询暂不可用")
	}
}
