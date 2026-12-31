package logic

import (
	"fmt"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// grantScopeDelta 按事务中的真实范围和设备清单记录差异，无变化时保留空字段集。
func grantScopeDelta(before, after *pb.GrantAdminDeviceScopeReply) *pb.AdminChange {
	change := &pb.AdminChange{}
	if before.DeviceScope != after.DeviceScope {
		change.ChangedFields = append(change.ChangedFields, "deviceScope")
	}
	change.AddedIds, change.RemovedIds = adminDelta(before.DeviceIds, after.DeviceIds)
	if len(change.AddedIds)+len(change.RemovedIds) > 0 {
		change.ChangedFields = append(change.ChangedFields, "deviceIds")
	}
	change.Summary = fmt.Sprintf("设备范围 %s → %s，设备数 %d → %d", before.DeviceScope, after.DeviceScope, len(before.DeviceIds), len(after.DeviceIds))
	return change
}

// grantFieldsDelta 仅记录可管理的字段编码和权限级别，不把历史自由文本写入审计。
func grantFieldsDelta(before, after *pb.GrantAdminFieldsReply) *pb.AdminChange {
	change := &pb.AdminChange{}
	oldLevels, newLevels := grantLevels(before), grantLevels(after)
	var differences []string
	for _, f := range grantfields.All() {
		oldLevel, newLevel := oldLevels[f.Code], newLevels[f.Code]
		if oldLevel == newLevel {
			continue
		}
		if oldLevel == "" {
			oldLevel = "hidden"
		}
		if newLevel == "" {
			newLevel = "hidden"
		}
		differences = append(differences, f.Code+" "+oldLevel+" → "+newLevel)
	}
	if len(differences) > 0 {
		change.ChangedFields = []string{"fields"}
		change.Summary = strings.Join(differences, "，")
	}
	return change
}

// grantLevels 将已知旧编码归到目录中的对应字段，同一字段优先保留写权限。
func grantLevels(reply *pb.GrantAdminFieldsReply) map[string]string {
	levels := make(map[string]string)
	for _, f := range reply.Fields {
		code := grantfields.Canonical(f.Code)
		if levels[code] != "write" {
			levels[code] = f.AccessLevel
		}
	}
	return levels
}
