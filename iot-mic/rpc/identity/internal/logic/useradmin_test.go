package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestUserAdminCreateValidation 确认建号前拒绝跨端凭证、无效手机号和越界资料。
func TestUserAdminCreateValidation(t *testing.T) {
	create := NewCreateUserLogic(t.Context(), &svc.ServiceContext{})
	for i, in := range []*pb.UserAdminCreateRequest{
		{Client: "mini", DisplayName: "小程序"},
		{Client: "mini", DisplayName: "小程序", Mobile: "letters"},
		{Client: "mini", DisplayName: "小程序", Mobile: "13000000000", Password: "never-accept"},
		{Client: "web", DisplayName: "后台"},
		{Client: "web", Username: " admin", DisplayName: "后台"},
		{Client: "web", Username: "test", DisplayName: "后台", Password: "short"},
		{Client: "web", Username: "test", DisplayName: "后台", Profile: &pb.UserAdminProfile{EmployeeNo: strings.Repeat("名", 65)}},
		{Client: "web", Username: "test", DisplayName: "后台", Profile: &pb.UserAdminProfile{AvatarKey: "https://example.invalid/avatar?signature=test"}},
		{Client: "web", Username: "test", DisplayName: "后台", Profile: &pb.UserAdminProfile{AvatarKey: "someone/else.png"}},
	} {
		if reply, err := create.CreateUser(in); status.Code(err) != codes.InvalidArgument || reply != nil {
			t.Fatalf("非法建号请求 %d 未拒绝，状态 %v", i, status.Code(err))
		}
	}
}

// TestUserAdminUpdateValidation 防止更新清空小程序登录手机号或把跨端凭证引入资料。
func TestUserAdminUpdateValidation(t *testing.T) {
	empty := ""
	update := NewUpdateUserLogic(t.Context(), &svc.ServiceContext{})
	for _, in := range []*pb.UserAdminUpdateRequest{
		{Client: "mini", DisplayName: "小程序", Mobile: &empty},
		{Client: "web", Username: "test", DisplayName: " "},
		{Client: "web", Username: "test", DisplayName: "后台", Profile: &pb.UserAdminProfile{JobTitle: strings.Repeat("职", 101)}},
		{Client: "web", Username: "test", DisplayName: "后台", Profile: &pb.UserAdminProfile{AvatarKey: "someone/else.png"}},
	} {
		if reply, err := update.UpdateUser(in); status.Code(err) != codes.InvalidArgument || reply != nil {
			t.Fatalf("无效编辑未拒绝，状态 %v", status.Code(err))
		}
	}
}

// TestUserAdminCommandValidation 拒绝未指明启停状态、小程序审批和跨端重置。
func TestUserAdminCommandValidation(t *testing.T) {
	ctx, s := t.Context(), &svc.ServiceContext{}
	if _, err := NewSetUserStatusLogic(ctx, s).SetUserStatus(&pb.UserAdminStatusRequest{Client: "web"}); status.Code(err) != codes.InvalidArgument {
		t.Error("未提供启停状态必须拒绝")
	}
	if _, err := NewApproveUserLogic(ctx, s).ApproveUser(&pb.UserAdminApproveRequest{Client: "mini"}); status.Code(err) != codes.InvalidArgument {
		t.Error("禁止小程序审批")
	}
	reset := NewResetUserPasswordLogic(ctx, s)
	for _, in := range []*pb.UserAdminResetRequest{
		{Client: "mini", NewPassword: "never-accept"},
		{Client: "web", NewPassword: "too short"},
		{Client: "web", NewPassword: strings.Repeat(" ", 12)},
		{Client: "web", NewPassword: strings.Repeat("字", 86)},
	} {
		if _, err := reset.ResetUserPassword(in); status.Code(err) != codes.InvalidArgument {
			t.Error("无效重置请求必须拒绝")
		}
	}
}

// TestUserAdminReadValidation 拒绝未知入口、不合法分页和无效关键词。
func TestUserAdminReadValidation(t *testing.T) {
	ctx, s := t.Context(), &svc.ServiceContext{}
	if _, err := NewGetUserLogic(ctx, s).GetUser(&pb.UserAdminGetRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Error("缺少目标入口必须拒绝")
	}
	list := NewListUsersLogic(ctx, s)
	for _, in := range []*pb.UserAdminListRequest{
		{Client: "web", Page: -1, PageSize: 20},
		{Client: "web", Page: 1, PageSize: 101},
		{Client: "web", Page: 1, PageSize: 20, Keyword: "a\x00b"},
	} {
		if _, err := list.ListUsers(in); status.Code(err) != codes.InvalidArgument {
			t.Error("无效列表查询必须拒绝")
		}
	}
}
