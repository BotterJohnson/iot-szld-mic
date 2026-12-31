import { expect, test } from "@playwright/test";
import { login, mockGateway } from "./gateway";

// 键盘搜索只展示匹配入口，进入结果后恢复全部导航。
test("搜索已授权页面并通过键盘进入", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await login(page);
  await expect(page.getByRole("navigation")).toBeVisible();
  await page.keyboard.press("Control+k");
  const search = page.getByRole("searchbox", { name: "搜索页面" });
  await expect(search).toBeFocused();
  await search.fill("登录");
  await expect(page.getByRole("link", { name: "个人主页" })).toHaveCount(0);
  await search.press("Enter");
  await expect(page).toHaveURL("/account/login-records");
  await expect(page.getByRole("link", { name: "个人主页" })).toBeVisible();
  await expect(search).toHaveValue("");
});

// 使用真实菜单结构模拟管理员恢复会话，业务请求全部在浏览器边界拦截。
async function adminWorkspace(page: import("@playwright/test").Page) {
  const state = { avatarReads: 0 };
  const profile = {
    userId: "7",
    username: "admin",
    displayName: "测试管理员",
    roles: [],
    permissions: [
      "account.view",
      "user.read",
      "user.create",
      "user.update",
      "user.status",
      "user.approve",
      "user.reset_password",
      "group.read",
      "role.read",
      "menu.read",
      "device_scope.update",
      "field_scope.read",
    ],
    menus: [
      {
        code: "account",
        title: "个人主页",
        kind: "page",
        route: "/account",
        icon: "",
        parentCode: "",
        sortOrder: 1,
      },
      {
        code: "m3_groups",
        title: "用户组目录",
        kind: "page",
        route: "/identity/groups",
        icon: "",
        parentCode: "",
        sortOrder: 2,
      },
    ],
  };
  await page.route(
    "/api/**",
    // 此处仅模拟进入工作区所需的身份、权限和空组列表。
    async (route) => {
      const path = new URL(route.request().url()).pathname;
      const now = Math.floor(Date.now() / 1000);
      const envelope = { code: 0, message: "成功", traceId: "0123456789abcdef0123456789abcdef" };
      if (path === "/api/v1/auth/restore")
        return route.fulfill({
          json: {
            ...envelope,
            data: {
              profile,
              accessToken: "mock",
              accessExpiresAt: now + 600,
              sessionExpiresAt: now + 3600,
            },
          },
        });
      if (path === "/api/v1/account/me")
        return route.fulfill({ json: { ...envelope, data: profile } });
      if (path === "/api/v1/account/avatar" && route.request().method() === "GET") {
        state.avatarReads++;
        return route.fulfill({
          status: 404,
          json: { ...envelope, code: 404, data: null, message: "资源不存在" },
        });
      }
      if (path === "/api/v1/identity/groups")
        return route.fulfill({ json: { ...envelope, data: { items: [] } } });
      return route.abort();
    },
  );
  return state;
}

// 大量权限按原序横向排列，窄屏还原单列。
test("个人中心在桌面分两列展示完整权限，窄屏单列", async ({ page }) => {
  await adminWorkspace(page);
  await page.goto("/account");
  const items = page.getByRole("main").getByRole("listitem");
  await expect(items).toHaveCount(12);
  const first = await items.first().boundingBox();
  const second = await items.nth(1).boundingBox();
  expect(first?.y).toBe(second?.y);
  await expect(items.last()).toContainText("field_scope.read");
  await page.setViewportSize({ width: 390, height: 844 });
  expect((await items.nth(1).boundingBox())?.y).toBeGreaterThan(
    (await items.first().boundingBox())?.y ?? 0,
  );
  expect(
    await page.evaluate(
      // 长权限码不得撑宽整个页面。
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
});

// 当前页面只显示一个一级标题，标题位于正文内。
test("管理入口使用正文标题，顶栏只保留标签名", async ({ page }) => {
  const state = await adminWorkspace(page);
  await page.goto("/identity/groups");
  await expect(
    page.getByRole("main").getByRole("heading", { name: "用户组目录", level: 1 }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
  await expect
    .poll(
      // 管理页无个人主页卡片，也必须读取当前用户的头像。
      () => state.avatarReads,
    )
    .toBe(1);
  await expect(page.getByRole("button", { name: "用户菜单" }).locator(".avatar")).toHaveText("测");
});

// 以真实 URL 和页面节点验证切换只隐藏旧实例，历史返回不重建正文。
test("工作区在侧栏、标签与浏览器历史之间复用页面", async ({ page }) => {
  await adminWorkspace(page);
  await page.goto("/account");
  const home = page.getByRole("heading", { name: "个人主页", level: 1 });
  await expect(home).toBeVisible();
  const original = await home.elementHandle();
  await page.getByRole("link", { name: "用户组" }).click();
  await expect(page).toHaveURL("/identity/groups");
  await expect(page.getByRole("tab", { name: "用户组", selected: true })).toBeVisible();
  await expect(page.getByRole("main")).toHaveCount(1);
  await expect(home).toHaveCount(0);
  await page.getByRole("tab", { name: "个人主页" }).click();
  await expect(page).toHaveURL("/account");
  await expect(home).toBeVisible();
  expect(await original?.isVisible()).toBe(true);
  await page.goBack();
  await expect(page).toHaveURL("/identity/groups");
  await expect(page.getByRole("tab", { name: "用户组", selected: true })).toBeVisible();
  await expect(page.getByRole("tab")).toHaveCount(2);
});

// 账号始终位于侧栏末端，短屏滚动和窄屏抽屉也可正常退出。
test("侧栏在两种主题和窄屏下保留账号菜单与导航", async ({ page }) => {
  await adminWorkspace(page);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/account");
  const rail = page.getByRole("complementary");
  const menu = rail.getByRole("button", { name: "用户菜单" });
  await expect(menu).toBeVisible();
  await expect(rail).toHaveCSS("width", "216px");
  await expect(rail.getByRole("link", { name: "个人主页" })).toHaveCSS("height", "40px");
  await expect(menu).toContainText("测试管理员");
  await expect(page.getByRole("banner").getByRole("button", { name: "用户菜单" })).toHaveCount(0);
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await page.setViewportSize({ width: 1024, height: 430 });
  await page.getByRole("button", { name: "收起侧栏" }).click();
  await menu.click();
  await expect(page.getByRole("menuitem", { name: "退出登录" })).toBeVisible();
  await page.keyboard.press("Escape");
  await page.setViewportSize({ width: 375, height: 700 });
  await expect(page.getByRole("banner").getByRole("button", { name: "用户菜单" })).toBeVisible();
  await page.getByRole("button", { name: "打开导航" }).click();
  const mobile = page.getByRole("dialog", { name: "导航" });
  await expect(page.getByRole("button", { name: "用户菜单" })).toHaveCount(1);
  await mobile.getByRole("button", { name: "用户菜单" }).click();
  await expect(page.getByRole("menuitem", { name: "退出登录" })).toBeVisible();
});
