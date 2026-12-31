import type { Page, Request, Route } from "@playwright/test";

// 与初始化脚本逐项核对页面、必要动作和实际请求资源。
export const entries = [
  ["users", "用户管理", "user.read"],
  ["groups", "用户组", "group.read"],
  ["roles", "角色管理", "role.read"],
  ["menus", "菜单管理", "menu.read"],
  ["permissions", "权限管理", "permission.read"],
  ["mini-users", "小程序用户", "mini.manage"],
] as const;

// 固定大整数编号可发现前端误转为浮点数导致的详情和更新路径偏差。
export const testUser = {
  id: "9007199254740993",
  client: "web",
  username: "qa.reader",
  displayName: "巡检人员",
  enabled: true,
  mobile: "",
  mobileVerified: false,
};

// 统一包装网关成功响应。
function success(route: Route, data: object) {
  return route.fulfill({
    json: { code: 0, message: "成功", data, traceId: "0123456789abcdef0123456789abcdef" },
  });
}

// 只在浏览器内模拟已登录会话和授权动作，所有未声明的请求均拒绝透传。
export async function identityGateway(page: Page, permissions: string[], populated = false) {
  // 同一模拟会话的截止时间固定，浏览器重载只更新访问令牌的有效期。
  const sessionExpiresAt = Math.floor(Date.now() / 1000) + 3600;
  const user = { ...testUser };
  const writes: Request[] = [];
  const reads: string[] = [];
  const profile = {
    userId: "100",
    username: "qa",
    displayName: "测试管理员",
    roles: ["operator"],
    permissions,
    menus: entries.map(
      // 即便错误下发多余菜单，缺少对应动作也应拒绝访问。
      ([slug, title], sortOrder) => ({
        code: `m3_${slug.replace("-", "_")}`,
        kind: "page",
        title,
        route: `/identity/${slug}`,
        sortOrder,
        parentCode: "",
        icon: "",
      }),
    ),
  };
  await page.route(
    "/api/**",
    // 仅模拟本套件声明的 HTTP 方法、入口和资源。
    async (route) => {
      const request = route.request();
      const { pathname, searchParams } = new URL(request.url());
      if (pathname === "/api/v1/auth/restore" && request.method() === "POST") {
        const now = Math.floor(Date.now() / 1000);
        return success(route, {
          profile,
          accessToken: "mock-qa",
          accessExpiresAt: now + 900,
          sessionExpiresAt,
        });
      }
      if (request.headers().authorization !== "Bearer mock-qa") return route.abort();
      if (pathname === "/api/v1/account/me" && request.method() === "GET")
        return success(route, profile);
      const resource = pathname.replace(/^\/api\/v1\/identity\//, "");
      if (request.method() === "GET") {
        // 没有设置头像时网关返回 404，浏览器应继续显示默认标识。
        if (pathname === "/api/v1/account/avatar" || resource === `users/${user.id}/avatar`)
          return route.fulfill({
            status: 404,
            json: {
              code: 404,
              data: null,
              message: "资源不存在",
              traceId: "0123456789abcdef0123456789abcdef",
            },
          });
        const client = searchParams.get("client");
        if (client !== "web" && client !== "mini") return route.abort();
        reads.push(`${client}/${resource}`);
        if (resource === "users")
          return success(route, {
            items: [
              client === "web"
                ? user
                : { ...user, client, mobile: "13800000000", displayName: "小程序访客" },
            ],
            total: 1,
          });
        if (resource === `users/${user.id}` && client === "web")
          return success(route, { user, profile: null });
        // 四字名称与常见长度的编码可暴露窄屏首列被操作区挤成单字竖排的问题。
        if (populated) {
          const item = { id: "18", client, code: "inspector", enabled: true };
          if (resource === "roles")
            return success(route, {
              items: [
                { ...item, name: "区域巡检", description: "查看设备信息", deviceScope: "selected" },
              ],
              total: 1,
            });
          if (resource === "groups")
            return success(route, {
              items: [{ ...item, name: "设备支持", parentId: "", memberCount: 8 }],
            });
          if (resource === "menus")
            return success(route, {
              items: [
                {
                  ...item,
                  title: "巡检管理",
                  kind: "page",
                  parentId: "",
                  route: "/identity/users",
                  icon: "",
                  sortOrder: 10,
                },
              ],
            });
        }
        if (resource === "roles") return success(route, { items: [], total: 0 });
        if (["groups", "menus", "permissions"].includes(resource))
          return success(route, { items: [] });
      } else {
        writes.push(request);
        if (
          request.method() === "PUT" &&
          resource === `users/${user.id}` &&
          permissions.includes("user.update")
        ) {
          const body: { displayName: string } = request.postDataJSON();
          user.displayName = body.displayName;
          return success(route, { id: user.id });
        }
      }
      return route.abort();
    },
  );
  return { writes, reads, profile };
}
