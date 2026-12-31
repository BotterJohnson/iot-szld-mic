import type { Page, Route } from "@playwright/test";
import { entries, identityGateway, testUser } from "./identity-gateway";

// 生成多页虚构账号，第二页倒数第二位使用可读取详情的固定大编号。
function directory(enabled: string | null) {
  const users = Array.from(
    { length: 80 },
    // 显示名称区分筛选结果，避免默认页和筛选页内容相同造成误判。
    (_, index) =>
      index === 76
        ? testUser
        : {
            ...testUser,
            id: String(index + 1),
            username: `worker${index + 1}`,
            displayName: `成员${index + 1}`,
            enabled: index % 2 === 0,
          },
  );
  return users.filter(
    // 按同一批数据计算页数，未筛选时共有四页。
    (user) => enabled === null || String(user.enabled) === enabled,
  );
}

// 模拟同一用户的个人主页与管理权限，支持重新加载和主动撤销用户管理权限。
export async function workspaceGateway(page: Page) {
  const permissions = ["account.view", "group.read", "user.read", "user.update"];
  const state = await identityGateway(page, permissions);
  const control = { usersAllowed: true, ...state };
  // 同一会话在刷新后仍沿用首次签发的会话截止时间。
  const sessionExpiresAt = Math.floor(Date.now() / 1000) + 3600;
  const pages = [["account", "个人主页", "account.view"], ...entries] as const;
  // 权限与菜单同步收回，读取当前状态而不复用旧会话的快照。
  function profile() {
    const current = permissions.filter(
      // 仅撤销用户相关动作，保留组列表及主页。
      (code) => control.usersAllowed || !code.startsWith("user."),
    );
    return {
      userId: "100",
      username: "qa",
      displayName: "测试管理员",
      roles: ["operator"],
      permissions: current,
      menus: pages
        .filter(
          // 网关仅返回获授权的入口。
          ([, , action]) => current.includes(action),
        )
        .map(
          // 主页与管理端路径遵守各自的路由契约。
          ([slug, title], sortOrder) => ({
            code: slug === "account" ? slug : `m3_${slug}`,
            title,
            kind: "page",
            parentCode: "",
            icon: "",
            sortOrder,
            route: slug === "account" ? "/account" : `/identity/${slug}`,
          }),
        ),
    };
  }
  // 特殊接口之外的详情、头像与分组仍由既有隔离网关接管，禁止真实请求。
  await page.route(
    "/api/**",
    // 严格按 HTTP 契约检查请求头和筛选参数。
    async (route) => {
      const request = route.request();
      const { pathname, searchParams } = new URL(request.url());
      const action = `${request.method()} ${pathname}`;
      if (action === "POST /api/v1/auth/restore") {
        const now = Math.floor(Date.now() / 1000);
        return ok(route, {
          profile: profile(),
          accessToken: "mock-qa",
          accessExpiresAt: now + 900,
          sessionExpiresAt,
        });
      }
      if (request.headers().authorization !== "Bearer mock-qa") return route.abort();
      if (action === "GET /api/v1/account/me") return ok(route, profile());
      if (action === "GET /api/v1/identity/users" && searchParams.get("client") === "web") {
        const size = Number(searchParams.get("pageSize"));
        const start = (Number(searchParams.get("page")) - 1) * size;
        const items = directory(searchParams.get("enabled"));
        return ok(route, { items: items.slice(start, start + size), total: items.length });
      }
      return route.fallback();
    },
  );
  return control;
}

// 返回标准成功响应，不生成真实身份或 Cookie。
function ok(route: Route, data: object) {
  return route.fulfill({
    json: { code: 0, message: "成功", data, traceId: "0123456789abcdef0123456789abcdef" },
  });
}
