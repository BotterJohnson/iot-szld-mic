package roleadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// roleItem 保留可空说明和有符号角色编号，避免浏览器数字精度损失。
func roleItem(item *identity.RoleAdminItem) types.RoleAdminItem {
	return types.RoleAdminItem{Id: strconv.FormatInt(item.Id, 10), Client: item.Client, Code: item.Code, Name: item.Name, Enabled: item.Enabled, Description: item.Description, DeviceScope: item.DeviceScope}
}

// roleBindings 为每个角色保留所有来源，空来源固定返回空数组。
func roleBindings(reply *identity.RoleAdminBindings, err error) (types.RoleAdminBindings, error) {
	var data types.RoleAdminBindings
	if err != nil {
		return data, err
	}
	data.Items = make([]types.RoleAdminBinding, 0, len(reply.Items))
	for _, item := range reply.Items {
		binding := types.RoleAdminBinding{Role: roleItem(item.Role), Direct: item.Direct, Groups: make([]types.RoleAdminSource, 0, len(item.Groups))}
		for _, source := range item.Groups {
			binding.Groups = append(binding.Groups, types.RoleAdminSource{GroupId: strconv.FormatInt(source.GroupId, 10), GroupName: source.GroupName, Enabled: source.Enabled})
		}
		data.Items = append(data.Items, binding)
	}
	return data, nil
}

// roleSet 严格校验十进制编号，只有显式传空数组时才允许清空。
func roleSet(ids []string) (*identity.RoleAdminRoleSet, error) {
	if ids == nil || len(ids) > 100 {
		return nil, status.ErrBadRequest
	}
	roles := &identity.RoleAdminRoleSet{RoleIds: make([]int64, 0, len(ids))}
	for _, raw := range ids {
		id, err := request.ParseID(raw)
		if err != nil {
			return nil, err
		}
		roles.RoleIds = append(roles.RoleIds, id)
	}
	return roles, nil
}

// roleResult 只对外返回操作目标编号，事务差异通过内部审计上下文传递。
func roleResult(ctx context.Context, reply *identity.RoleAdminResult, err error) (types.RoleAdminResult, error) {
	if err != nil {
		return types.RoleAdminResult{}, err
	}
	middleware.MarkAdminChange(ctx, reply.GetChange())
	return types.RoleAdminResult{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
