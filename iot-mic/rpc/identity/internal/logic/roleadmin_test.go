package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRoleAdminRejectInvalidInput 在访问授权库前拒绝隐式清空、重复角色及非法实体。
func TestRoleAdminRejectInvalidInput(t *testing.T) {
	ctx, s := t.Context(), &svc.ServiceContext{}
	for _, set := range []*pb.RoleAdminRoleSet{nil, {RoleIds: []int64{-1, -1}}, {RoleIds: make([]int64, 101)}} {
		in := &pb.RoleAdminReplaceRequest{Client: "web", Roles: set}
		if r, err := NewReplaceUserRolesLogic(ctx, s).ReplaceUserRoles(in); r != nil || status.Code(err) != codes.InvalidArgument {
			t.Fatal("未拒绝非法直接授权")
		}
		if r, err := NewReplaceGroupRolesLogic(ctx, s).ReplaceGroupRoles(in); r != nil || status.Code(err) != codes.InvalidArgument {
			t.Fatal("未拒绝非法组授权")
		}
	}
	if r, err := NewCreateRoleLogic(ctx, s).CreateRole(&pb.RoleAdminCreateRequest{Client: "web", Code: "x", Name: "角色"}); r != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatal("未传启用状态时不得创建")
	}
	if r, err := NewUpdateRoleLogic(ctx, s).UpdateRole(&pb.RoleAdminUpdateRequest{Client: "web", Code: "x", Name: strings.Repeat("角", 101)}); r != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatal("未拒绝超长名称")
	}
	if r, err := NewSetRoleStatusLogic(ctx, s).SetRoleStatus(&pb.RoleAdminStatusRequest{Client: "web"}); r != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatal("禁止隐式停用角色")
	}
	if r, err := NewListRolesLogic(ctx, s).ListRoles(&pb.RoleAdminListRequest{Client: "web", Page: 1, PageSize: 101}); r != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatal("未拒绝过大分页")
	}
}
