import type { Profile } from "@/api/session";

// 后端负责同角色授权筛选，前端仅接入已实现的页面和对应动作。
const pages = {
  "/devices": "device.read",
  "/device-catalog": "device_catalog.read",
  "/device-location": "location.read",
  "/location-policies": "location_policy.read",
  "/firmware": "firmware.read",
  "/ota": "ota.read",
  "/rhythm/versions": "rhythm.read",
  "/rhythm/library": "rhythm_legacy.read",
  "/platform/dictionaries": "platform_dict.read",
  "/platform/parameters": "platform_config.read",
  "/platform/files": "platform_file.read",
  "/platform/login-audit": "platform_login.read",
  "/platform/operations": "platform_operation.read",
  "/platform/jobs": "platform_job.read",
  "/platform/job-logs": "platform_job_log.read",
  "/platform/retention": "platform_retention.manage",
  "/platform/notices": "platform_notice.read",
  "/platform/inbox": "platform_inbox.read",
  "/platform/services": "platform_monitor.read",
  "/account": "account.view",
  "/account/login-records": "login_log.view",
  "/identity/users": "user.read",
  "/identity/groups": "group.read",
  "/identity/roles": "role.read",
  "/identity/menus": "menu.read",
  "/identity/permissions": "permission.read",
  "/identity/mini-users": "mini.manage",
};

// 工作区允许打开的站内路由。
export type AccountRoute = keyof typeof pages;

// 排除未实现的路径和外部链接。
function knownRoute(route: string): route is AccountRoute {
  return Object.hasOwn(pages, route);
}

// 后端菜单决定顺序和标题，重复地址保留首个获准入口。
export function accountAccess(profile: Profile) {
  const links: { route: AccountRoute; title: string }[] = [];
  const seen = new Set<AccountRoute>();
  const { menus, permissions } = profile;
  for (const item of menus.toSorted(
    // 按管理端配置排列展示。
    (a, b) => a.sortOrder - b.sortOrder,
  )) {
    const { route, title } = item;
    if (knownRoute(route) && !seen.has(route) && permissions.includes(pages[route])) {
      seen.add(route);
      links.push({ route, title });
    }
  }
  const sources = permissions.includes("login_log.source") && seen.has("/account/login-records");
  return { links, sources };
}
