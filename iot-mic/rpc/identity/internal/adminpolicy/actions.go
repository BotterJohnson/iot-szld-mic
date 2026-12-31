// Package adminpolicy 为初始化与运行时提供同一份管理员动作清单。
package adminpolicy

// Actions 返回管理后台全部必备动作，独立于角色名称与用户 ID。
func Actions() []string {
	return []string{
		"account.view",
		"user.read", "user.create", "user.update", "user.status", "user.approve", "user.reset_password",
		"group.read", "group.create", "group.update", "group.status", "group.members",
		"role.read", "role.create", "role.update", "role.status", "role.delete", "role.assign",
		"permission.read", "permission.create", "permission.update", "permission.status", "permission.grant", "permission.preview",
		"menu.read", "menu.create", "menu.update", "menu.status", "menu.grant",
		"device_scope.read", "device_scope.update", "device_scope.all",
		"field_scope.read", "field_scope.update", "mini.manage", "mini.operations",
	}
}
