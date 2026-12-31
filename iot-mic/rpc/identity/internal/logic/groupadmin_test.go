package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestGroupAdminMissingMembers 直接调用 RPC 漏传成员集合时，不能发起清空事务。
func TestGroupAdminMissingMembers(t *testing.T) {
	l := NewReplaceGroupMembersLogic(t.Context(), &svc.ServiceContext{})
	_, err := l.ReplaceGroupMembers(&pb.GroupAdminReplaceGroupMembersRequest{Client: "web", ActorId: 11, Id: 99})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatal("缺省集合必须在数据库操作前拒绝")
	}
}

// TestGroupAdminValidation RPC 层拒绝缺失状态、空组名和过长编码，避免绕过网关校验。
func TestGroupAdminValidation(t *testing.T) {
	ctx := t.Context()
	deps := &svc.ServiceContext{}
	enabled := false
	create := NewCreateGroupLogic(ctx, deps)
	for _, in := range []*pb.GroupAdminCreateGroupRequest{
		{Client: "web", Code: "a", Name: "运营"},
		{Client: "web", Code: "a", Name: " ", Enabled: &enabled},
		{Client: "web", Code: strings.Repeat("组", 65), Name: "运营", Enabled: &enabled},
	} {
		if _, err := create.CreateGroup(in); status.Code(err) != codes.InvalidArgument {
			t.Fatal("未拒绝非法创建参数")
		}
	}
	if _, err := NewSetGroupStatusLogic(ctx, deps).SetGroupStatus(&pb.GroupAdminSetGroupStatusRequest{Client: "web"}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("缺失状态不能等于停用")
	}
}
