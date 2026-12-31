package preview_test

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/preview"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// TestWriteCannotCombineRoles 两个角色各能写一个字段时，不能拼成同时写两个字段的授权。
func TestWriteCannotCombineRoles(t *testing.T) {
	id := int64(0)
	req := &pb.PreviewPermissionRequest{Client: "web", Action: "device.update", DeviceId: &id, WriteFields: []string{"name", "is_wifi_config"}}
	snapshot := preview.Snapshot{Enabled: true, ActionEnabled: true, Roles: []*pb.PreviewRole{
		{RoleId: 0, ActionMatched: true, ScopeMatched: true, Fields: []*pb.PreviewField{{Code: "name", AccessLevel: "write"}}},
		{RoleId: -1, ActionMatched: true, ScopeMatched: true, Fields: []*pb.PreviewField{{Code: "is_wifi_config", AccessLevel: "write"}}},
	}}
	denied := snapshot.Decide(req)
	if denied.Allowed || denied.ReasonCode != "fields_denied" || denied.Roles[0].Matched || denied.Roles[1].Matched || len(denied.WritableFields) != 0 {
		t.Fatal("跨角色写权限不应合并")
	}
	snapshot.Roles[0].Fields = append(snapshot.Roles[0].Fields, &pb.PreviewField{Code: "is_wifi_config", AccessLevel: "write"})
	if snapshot.Decide(req).Allowed {
		t.Fatal("不能绕过 V2 数据库判定")
	}
	snapshot.DeviceAllowed = true
	result := snapshot.Decide(req)
	if !result.Allowed || !result.Roles[0].Matched || result.Roles[1].Matched || len(result.WritableFields) != 2 || len(result.ReadableFields) != 2 {
		t.Fatal("单个角色覆盖全部字段且 V2 判定允许时应准入")
	}
}
