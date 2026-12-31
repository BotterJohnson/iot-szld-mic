package menuadmin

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

// menuClient 记录菜单授权的真实 RPC 请求，隔离下游服务。
type menuClient struct {
	identity.Identity
	request *identity.MenuAdminMenuIdsRequest
}

// ReplaceRoleMenus 回显提交编号，验证空数组在强类型边界不丢失。
func (m *menuClient) ReplaceRoleMenus(_ context.Context, in *identity.MenuAdminMenuIdsRequest, _ ...grpc.CallOption) (*identity.MenuAdminMenuIdsReply, error) {
	m.request = in
	return &identity.MenuAdminMenuIdsReply{MenuIds: in.Targets.MenuIds}, nil
}

// TestRoleMenus 明确区分未传列表和显式清空，数字在浏览器范围之外仍保留完整精度。
func TestRoleMenus(t *testing.T) {
	client := &menuClient{}
	logic := NewReplaceRoleMenusLogic(t.Context(), &svc.ServiceContext{Identity: client})
	req := &types.MenuAdminMenuIdsRequest{Client: "web", Id: "-1"}
	if _, err := logic.ReplaceRoleMenus(77, req); err != status.ErrBadRequest || client.request != nil {
		t.Fatal("缺省编号列表不得清空授权")
	}
	req.MenuIds = []string{"01"}
	if _, err := logic.ReplaceRoleMenus(77, req); err != status.ErrBadRequest || client.request != nil {
		t.Fatal("非法编号必须在下游调用前拒绝")
	}
	for _, ids := range [][]string{{}, {"0", "-2", "9007199254740993"}} {
		req.MenuIds = ids
		out, err := logic.ReplaceRoleMenus(77, req)
		got := client.request
		if err != nil || got == nil || got.ActorId != 77 || got.Client != "web" || got.Id != -1 || got.Targets == nil || out.MenuIds == nil || !slices.Equal(out.MenuIds, ids) {
			t.Fatalf("菜单授权编号或操作者传递错误 %v", err)
		}
	}
}
