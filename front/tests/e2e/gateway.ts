import type { Page, Request, Route } from "@playwright/test";
import { mockCaptcha, selectMockPoints } from "./captcha";

// 区分完整访问、只读列表、仅主页和仅登录记录四种授权。
type Account = "admin" | "reader" | "limited" | "records";
const users = {
  admin: "管理人员",
  reader: "只读人员",
  limited: "普通人员",
  records: "记录查看人员",
};

// 按模拟账号的当前权限构造菜单。撤权不会更换账号或使令牌失效。
function profile(account: Account, recordsAllowed: boolean) {
  const permissions = account === "records" ? [] : ["account.view"];
  const menus =
    account === "records"
      ? []
      : [
          {
            code: "account",
            parentCode: "",
            title: "个人主页",
            kind: "page",
            route: "/account",
            icon: "",
            sortOrder: 1,
          },
        ];
  if (recordsAllowed && account !== "limited") {
    permissions.push("login_log.view");
    menus.push({
      code: "login_log",
      parentCode: "",
      title: "登录记录",
      kind: "page",
      route: "/account/login-records",
      icon: "",
      sortOrder: 2,
    });
    if (account === "admin") permissions.push("login_log.source");
  }
  return {
    userId: { admin: "1", reader: "2", limited: "3", records: "4" }[account],
    username: account,
    displayName: users[account],
    roles: [account],
    permissions,
    menus,
  };
}

// 模拟网关的统一错误格式，使用固定追踪标识验证页面能提供排查依据。
function reject(route: Route, status: 401 | 403) {
  return route.fulfill({
    status,
    json: {
      code: status,
      message: status === 401 ? "未登录或凭证无效" : "权限不足",
      data: null,
      traceId: "0123456789abcdef0123456789abcdef",
    },
  });
}

// 仅拦截浏览器 HTTP 边界，未声明的管理端请求一律失败，禁止透传到真实网关。
export async function mockGateway(page: Page) {
  const submissions: Request[] = [];
  const state = {
    recordsAllowed: true,
    expired: false,
    restores: 0,
    logouts: 0,
    sources: 0,
    submissions,
  };
  let account: Account | undefined;
  await page.route(
    "/api/**",
    // 使用浏览器实际发送的会话 Cookie 和 Bearer 头校验恢复、查询及退出行为。
    async (route) => {
      const request = route.request();
      const action = `${request.method()} ${new URL(request.url()).pathname}`;
      const hasSession =
        account &&
        !state.expired &&
        (await request.headerValue("cookie"))?.includes(`iot_session=mock-${account}`);
      const now = Math.floor(Date.now() / 1000);
      if (action === "POST /api/v1/auth/login" || action === "POST /api/v1/auth/restore") {
        if (action.endsWith("/login")) {
          submissions.push(request);
          const body: { username: string; password: string } = request.postDataJSON();
          if (
            (body.username !== "admin" &&
              body.username !== "reader" &&
              body.username !== "limited" &&
              body.username !== "records") ||
            body.password !== "mock-pass"
          )
            return reject(route, 401);
          account = body.username;
          state.expired = false;
        } else {
          if (!hasSession) return reject(route, 401);
          state.restores++;
        }
        if (!account) return reject(route, 401);
        return route.fulfill({
          headers: {
            "Set-Cookie": `iot_session=mock-${account}; Path=/api/v1/auth; HttpOnly; SameSite=Strict`,
          },
          json: {
            code: 0,
            message: "成功",
            traceId: "mock-login",
            data: {
              profile: profile(account, state.recordsAllowed),
              accessToken: `mock-access-${account}`,
              accessExpiresAt: now + 900,
              sessionExpiresAt: now + 3600,
            },
          },
        });
      }
      if (action === "POST /api/v1/auth/logout" && hasSession) {
        account = undefined;
        state.logouts++;
        return route.fulfill({
          headers: { "Set-Cookie": "iot_session=; Path=/api/v1/auth; Max-Age=0; HttpOnly" },
          json: { code: 0, message: "成功", traceId: "mock-logout", data: { loggedOut: true } },
        });
      }
      if (
        !account ||
        state.expired ||
        request.headers().authorization !== `Bearer mock-access-${account}`
      )
        return reject(route, 401);
      const current = profile(account, state.recordsAllowed);
      // 普通登录用例未设置头像，服务端以 404 表示没有图片。
      if (action === "GET /api/v1/account/avatar")
        return route.fulfill({
          status: 404,
          json: { code: 404, message: "资源不存在", traceId: "mock-avatar", data: null },
        });
      if (action === "GET /api/v1/account/me")
        return route.fulfill({
          json: { code: 0, message: "成功", traceId: "mock-me", data: current },
        });
      const sources = action === "GET /api/v1/account/login-records/sources";
      if (sources || action === "GET /api/v1/account/login-records") {
        if (sources) state.sources++;
        if (!current.permissions.includes(sources ? "login_log.source" : "login_log.view"))
          return reject(route, 403);
        return route.fulfill({
          json: {
            code: 0,
            message: "成功",
            traceId: "mock-records",
            data: {
              items: [
                {
                  occurredAt: now - 10,
                  result: "success",
                  ...(sources ? { sourceNetwork: "192.0.2.0/24" } : {}),
                },
              ],
            },
          },
        });
      }
      return route.abort();
    },
  );
  const captcha = await mockCaptcha(page, "login");
  return Object.assign(state, captcha);
}

// 通过实际表单进入模拟账号，等待应用显示已登录导航。
export async function login(page: Page, account: Account = "admin") {
  await page.getByLabel("用户名", { exact: true }).fill(account);
  await page.getByLabel("密码", { exact: true }).fill("mock-pass");
  await page.getByRole("button", { name: "登录", exact: true }).click();
  await selectMockPoints(page);
  await page.getByRole("button", { name: "用户菜单" }).waitFor();
}

// 使用用户菜单退出，等待登录表单重新可用后才能切换账号。
export async function logout(page: Page) {
  await page.getByRole("button", { name: "用户菜单" }).click();
  await page.getByText("退出登录", { exact: true }).click();
  await page.getByLabel("用户名", { exact: true }).waitFor();
}
