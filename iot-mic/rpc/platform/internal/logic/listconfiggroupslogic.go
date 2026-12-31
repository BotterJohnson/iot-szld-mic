package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListConfigGroupsLogic 处理分页检索参数分组请求。
type ListConfigGroupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListConfigGroupsLogic 为分页检索参数分组绑定平台服务。
func NewListConfigGroupsLogic(ctx context.Context, s *svc.ServiceContext) *ListConfigGroupsLogic {
	return &ListConfigGroupsLogic{ctx: ctx, svcCtx: s}
}

// ListConfigGroups 分页检索参数分组。
func (l *ListConfigGroupsLogic) ListConfigGroups(in *pb.SettingPage) (*pb.SettingConfigGroupList, error) {
	return settingCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Settings.ListConfigGroups)
}
