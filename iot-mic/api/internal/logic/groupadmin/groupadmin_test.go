package groupadmin

import (
	"context"
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// groupAdminClient 记录一次组成员请求，供网关边界验证。
type groupAdminClient struct {
	identity.Identity
	received *identity.GroupAdminReplaceGroupMembersRequest
}

// ReplaceGroupMembers 保留网关发出的操作者及成员编号。
func (c *groupAdminClient) ReplaceGroupMembers(_ context.Context, in *identity.GroupAdminReplaceGroupMembersRequest, _ ...grpc.CallOption) (*identity.GroupAdminResult, error) {
	c.received = in
	return &identity.GroupAdminResult{Id: in.Id}, nil
}

// TestGroupAdminReplace 区分缺失和清空，保留零值、负数和大整数。
func TestGroupAdminReplace(t *testing.T) {
	client := &groupAdminClient{}
	l := NewReplaceGroupMembersLogic(t.Context(), &svc.ServiceContext{Identity: client})
	req := &types.GroupAdminReplaceGroupMembersRequest{Id: "-8", Client: "web"}
	for _, ids := range [][]string{nil, {"abc"}, {"9223372036854775808"}} {
		req.UserIds = ids
		if _, err := l.ReplaceGroupMembers(11, req); err != status.ErrBadRequest || client.received != nil {
			t.Fatal("无效成员不应下发")
		}
	}
	req.UserIds = []string{"0", "-4", "9223372036854775807"}
	out, err := l.ReplaceGroupMembers(11, req)
	if err != nil || out.Id != "-8" || client.received.ActorId != 11 || !slices.Equal(client.received.GetMembers().GetUserIds(), []int64{0, -4, 9223372036854775807}) {
		t.Fatal("编号转换异常")
	}
	req.UserIds = []string{}
	if _, err = l.ReplaceGroupMembers(11, req); err != nil || client.received.GetMembers() == nil || len(client.received.GetMembers().GetUserIds()) != 0 {
		t.Fatal("显式空数组应允许")
	}
}
