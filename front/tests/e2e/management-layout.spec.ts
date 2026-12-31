import { expect, type Locator, type Page, test } from "@playwright/test";
import { identityGateway, testUser } from "./identity-gateway";

// 仅模拟名单和两份独立的账号资料，登录态与未知请求仍由隔离网关处理。
async function directory(page: Page) {
  const state = await identityGateway(page, ["user.read", "menu.read"], true);
  const users = [
    testUser,
    { ...testUser, id: "82", username: "night.shift", displayName: "值班人员" },
  ];
  await page.route(
    "/api/v1/identity/users**",
    // 从真实请求路径提取编号，避免误将上一条记录用于当前详情。
    async (route) => {
      const request = route.request();
      const { pathname, searchParams } = new URL(request.url());
      if (
        request.method() !== "GET" ||
        request.headers().authorization !== "Bearer mock-qa" ||
        searchParams.get("client") !== "web"
      )
        return route.fallback();
      const segment = pathname.split("/").at(-1);
      const target = users.find(
        // 保持长编号的字符串精度。
        (user) => user.id === segment,
      );
      if (segment !== "users" && !target) return route.fallback();
      const data = target
        ? {
            user: target,
            profile: {
              realName: target.id === "82" ? "林一" : "陈禾",
              employeeNo: target.id === "82" ? "00082" : "00026",
              email: "",
              departmentName: "运维部",
              jobTitle: "值班员",
              remark: "",
            },
          }
        : { items: users, total: users.length };
      return route.fulfill({
        json: { code: 0, message: "成功", data, traceId: "0123456789abcdef0123456789abcdef" },
      });
    },
  );
  return state;
}

// 使用可见区域比较三栏的相对位置，允许列宽随设备变化。
async function bounds(locator: Locator) {
  await expect(locator).toBeVisible();
  const rect = await locator.boundingBox();
  if (!rect) throw new Error("未找到可见区域");
  return rect;
}

// 详情打开后仍可直接操作列表，资料只随当前选择更新。
test("桌面三栏并排，切换用户和收起详情均不遮挡列表", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const { writes } = await directory(page);
  await page.goto("/identity/users");
  const list = page.getByRole("table");
  const before = await bounds(list);
  const first = page.getByRole("button", { name: testUser.displayName, exact: true });
  await first.click();
  const detail = page.getByRole("dialog", { name: "用户详情" });
  await expect(detail.getByText("00026", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "点击遮罩收起" })).toHaveCount(0);
  const nav = await bounds(page.getByRole("navigation", { name: "主导航" }));
  const panel = await bounds(detail);
  const table = await bounds(list);
  expect(nav.x + nav.width).toBeLessThanOrEqual(table.x);
  expect(table.x + table.width).toBeLessThanOrEqual(panel.x);
  expect(table.width).toBeLessThan(before.width);
  const next = page.getByRole("button", { name: "值班人员", exact: true });
  await next.click();
  await expect(detail.getByText("00082", { exact: true })).toBeVisible();
  await expect(detail.getByText("00026", { exact: true })).toHaveCount(0);
  await expect(list.getByRole("row", { selected: true })).toHaveCount(1);
  await expect(list.getByRole("row", { selected: true })).toContainText("值班人员");
  await detail.getByRole("button", { name: "关闭面板" }).click();
  await expect(detail).toBeHidden();
  await expect(list.getByRole("row", { selected: true })).toHaveCount(0);
  await expect
    .poll(
      // 关闭详情后的列表重新占满原可用宽度。
      async () => (await bounds(list)).width,
    )
    .toBeCloseTo(before.width, 0);
  expect(writes).toHaveLength(0);
});

// 宽屏菜单管理沿用同一工作区，跟随系统与手动主题切换均不重置页面。
test("1920 桌面菜单管理使用侧栏账号入口和三档主题", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.emulateMedia({ colorScheme: "dark" });
  await directory(page);
  await page.goto("/identity/menus");
  const main = page.getByRole("main");
  const table = main.getByRole("table");
  await expect(table.getByText("inspector", { exact: true })).toBeVisible();
  await expect(main.getByRole("heading", { level: 1, name: "菜单管理" })).toBeVisible();
  const sidebar = page.getByRole("complementary");
  const account = sidebar.getByRole("button", { name: "用户菜单" });
  const box = await bounds(account);
  expect(box.y).toBeGreaterThan(1080 / 2);
  const header = page.getByRole("banner");
  await expect(header.getByRole("button", { name: "用户菜单" })).toHaveCount(0);
  const root = page.locator("html");
  await expect(root).toHaveCSS("color-scheme", "dark");
  const trigger = header.getByRole("button", { name: "切换主题" });
  await trigger.click();
  const auto = page.getByRole("menuitemradio", { name: "跟随系统" });
  await expect(auto).toHaveAttribute("aria-checked", "true");
  await page.getByRole("menuitemradio", { name: "浅色" }).click();
  await expect(root).toHaveCSS("color-scheme", "light");
  await page.emulateMedia({ colorScheme: "light" });
  await trigger.click();
  await page.getByRole("menuitemradio", { name: "深色" }).click();
  await expect(root).toHaveCSS("color-scheme", "dark");
  await trigger.click();
  await auto.click();
  await expect(root).toHaveCSS("color-scheme", "light");
  await page.emulateMedia({ colorScheme: "dark" });
  await expect(root).toHaveCSS("color-scheme", "dark");
  await expect(page).toHaveURL("/identity/menus");
  await expect(table.getByText("inspector", { exact: true })).toBeVisible();
  expect(
    await table.evaluate(
      // 桌面宽屏应能看到所有操作列。
      (grid) => grid.getBoundingClientRect().right <= innerWidth,
    ),
  ).toBe(true);
  await account.click();
  await expect(page.getByText("退出登录", { exact: true })).toBeVisible();
});
