import { expect, it } from "vitest";
import { permissionNames } from "./labels";

// 覆盖初始化动作和已有登录记录权限，未登记的动态动作仍由主页展示原码。
it("个人主页为内置权限提供中文名称，未知动作保留原码回退", () => {
  const actions = {
    account: ["view"],
    login_log: ["view", "source"],
    user: ["read", "create", "update", "status", "approve", "reset_password"],
    group: ["read", "create", "update", "status", "members"],
    role: ["read", "create", "update", "status", "delete", "assign"],
    permission: ["read", "create", "update", "status", "grant", "preview"],
    menu: ["read", "create", "update", "status", "grant"],
    device_scope: ["read", "update", "all"],
    field_scope: ["read", "update"],
    mini: ["manage", "operations"],
    device: ["read", "update"],
    firmware: ["upgrade"],
  };
  for (const [resource, verbs] of Object.entries(actions)) {
    for (const verb of verbs) {
      const code = `${resource}.${verb}`;
      expect(permissionNames.get(code), code).toMatch(/\p{Script=Han}/u);
    }
  }
  expect(permissionNames.get("device_scope.all")).toBe("授予全部设备范围");
  expect(permissionNames.get("permission.grant")).toBe("授予动作");
  expect(permissionNames.get("menu.grant")).toBe("授权菜单");
  expect(permissionNames.get("custom.unknown")).toBeUndefined();
});
