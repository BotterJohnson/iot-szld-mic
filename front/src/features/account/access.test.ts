import { expect, it } from "vitest";
import type { Profile } from "@/api/session";
import { accountAccess } from "./access";

// 菜单和页面权限需同时生效，单独的动作权限不可绕过页面。
it("登录记录菜单、直达入口和网段动作根据权限一起收回", () => {
  const profile: Profile = {
    userId: "10",
    username: "u",
    displayName: "",
    roles: [],
    permissions: ["login_log.view", "login_log.source"],
    menus: [
      {
        code: "records",
        title: "我的登录记录",
        kind: "menu",
        icon: "",
        route: "/account/login-records",
        sortOrder: 2,
        parentCode: "",
      },
    ],
  };
  expect(accountAccess(profile).links).toHaveLength(1);
  expect(accountAccess(profile).sources).toBe(true);
  profile.permissions = ["login_log.view"];
  expect(accountAccess(profile).sources).toBe(false);
  profile.permissions = ["login_log.source"];
  expect(accountAccess(profile).links).toHaveLength(0);
  expect(accountAccess(profile).sources).toBe(false);
  profile.permissions = ["login_log.view"];
  profile.menus = [];
  expect(accountAccess(profile).links).toHaveLength(0);
});

// 核对真实管理入口必须同时满足后端菜单和动作，重复或未知地址不得进入导航。
it("仅按服务端顺序开放已授权管理入口，撤权后移除页面", () => {
  const profile: Profile = {
    userId: "21",
    username: "operator",
    displayName: "",
    roles: [],
    permissions: [
      "user.read",
      "mini.manage",
      "group.read",
      "menu.read",
      "permission.read",
      "role.read",
    ],
    menus: [
      "users",
      "groups",
      "roles",
      "menus",
      "permissions",
      "mini-users",
      "unknown",
      "groups",
    ].map(
      // 用逆序菜单检查入口排序和重复地址处理。
      (name, index) => ({
        code: String(index),
        parentCode: "",
        title: name,
        kind: "page",
        route: `/identity/${name}`,
        icon: "",
        sortOrder: 10 - index,
      }),
    ),
  };
  expect(
    accountAccess(profile).links.map(
      // 仅比较可访问路由，标题由管理员配置。
      (link) => link.route,
    ),
  ).toEqual([
    "/identity/groups",
    "/identity/mini-users",
    "/identity/permissions",
    "/identity/menus",
    "/identity/roles",
    "/identity/users",
  ]);
  profile.permissions = ["mini.manage", "mini.operations", "device_scope.read"];
  expect(accountAccess(profile).links).toEqual([
    { route: "/identity/mini-users", title: "mini-users" },
  ]);
  profile.permissions = ["group.read"];
  expect(accountAccess(profile).links).toEqual([{ route: "/identity/groups", title: "groups" }]);
  profile.menus = [];
  expect(accountAccess(profile).links).toEqual([]);
});

// 设备查询与目录分别授权，候选查询和目录写入均不授予页面访问权。
it("设备入口同时核对菜单与各自的读取权限", () => {
  const profile: Profile = {
    userId: "21",
    username: "operator",
    displayName: "",
    roles: [],
    permissions: ["device_scope.read", "device_catalog.write"],
    menus: ["devices", "device-catalog"].map(
      // 按路由构造两条互相独立的页面菜单。
      (code, sortOrder) => ({
        code,
        sortOrder,
        route: `/${code}`,
        title: code,
        kind: "page",
        parentCode: "",
        icon: "",
      }),
    ),
  };
  expect(accountAccess(profile).links).toEqual([]);
  profile.permissions = ["device.read"];
  expect(accountAccess(profile).links).toEqual([{ route: "/devices", title: "devices" }]);
  profile.permissions = ["device_catalog.read"];
  expect(accountAccess(profile).links).toEqual([
    { route: "/device-catalog", title: "device-catalog" },
  ]);
  profile.menus = [];
  expect(accountAccess(profile).links).toEqual([]);
});

// 新工作区逐个绑定读取权限，避免其他页签或同模块写入权代替菜单授权。
it.each([
  ["/device-location", "location.read"],
  ["/location-policies", "location_policy.read"],
  ["/firmware", "firmware.read"],
  ["/ota", "ota.read"],
  ["/rhythm/versions", "rhythm.read"],
  ["/rhythm/library", "rhythm_legacy.read"],
  ["/platform/dictionaries", "platform_dict.read"],
  ["/platform/parameters", "platform_config.read"],
  ["/platform/files", "platform_file.read"],
  ["/platform/login-audit", "platform_login.read"],
  ["/platform/operations", "platform_operation.read"],
  ["/platform/jobs", "platform_job.read"],
  ["/platform/job-logs", "platform_job_log.read"],
  ["/platform/retention", "platform_retention.manage"],
  ["/platform/notices", "platform_notice.read"],
  ["/platform/inbox", "platform_inbox.read"],
  ["/platform/services", "platform_monitor.read"],
])(
  "按菜单和独立权限核验 %s",
  // 每次只允许最小权限，并同时检查撤销菜单与读权的效果。
  (route, permission) => {
    const profile: Profile = {
      userId: "42",
      username: "reader",
      displayName: "",
      roles: [],
      permissions: [permission],
      menus: [
        {
          code: "business",
          title: "业务",
          kind: "page",
          icon: "",
          route,
          sortOrder: 1,
          parentCode: "",
        },
      ],
    };
    expect(accountAccess(profile).links).toEqual([{ route, title: "业务" }]);
    expect(accountAccess({ ...profile, menus: [] }).links).toEqual([]);
    expect(
      accountAccess({
        ...profile,
        permissions: ["device.read", "rhythm.write", "platform_notice.write"],
      }).links,
    ).toEqual([]);
  },
);
