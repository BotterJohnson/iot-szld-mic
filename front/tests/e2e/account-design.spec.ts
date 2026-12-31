import { expect, test } from "@playwright/test";
import { login, mockGateway } from "./gateway";

// 个人资料使用与用户详情一致的头像位置，窄屏也能读取角色、会话和权限码。
test("个人主页在两种主题和宽度下保留资料与全部权限", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await login(page);
  const main = page.getByRole("main");
  const details = main.getByRole("region", { name: "个人资料" });
  const permissions = main.getByRole("list", { name: "我的权限" });
  await expect(details).toBeVisible();
  await expect(details.getByText("管理人员")).toBeVisible();
  await expect(details.getByText("会话到期时间")).toBeVisible();
  await expect(permissions.getByRole("listitem")).toHaveCount(3);
  await expect(permissions).toContainText("login_log.source");
  for (const width of [1440, 360]) {
    await page.setViewportSize({ width, height: 860 });
    await page.emulateMedia({ colorScheme: width === 360 ? "dark" : "light" });
    const wave = await details.locator(".users-wave-banner").boundingBox();
    const avatar = await details.getByRole("button", { name: "管理头像" }).boundingBox();
    if (!wave || !avatar) throw new Error("资料头或头像不可见");
    expect(avatar.y).toBeLessThan(wave.y + wave.height);
    expect(avatar.y + avatar.height).toBeGreaterThan(wave.y + wave.height);
    expect(
      await main.evaluate(
        // 整页内容应在可视宽度内换行。
        (node) => node.scrollWidth <= node.clientWidth,
      ),
    ).toBe(true);
  }
});

// 在窄屏主动显示网段后应能看全三列，隐藏后整列及其值一并移除。
test("登录记录在窄屏保留完整表头、结果与可控来源", async ({ page }) => {
  const state = await mockGateway(page);
  await page.goto("/login");
  await login(page);
  await page.getByRole("link", { name: "登录记录" }).click();
  const table = page.getByRole("table", { name: "我的登录记录" });
  await expect(table.getByRole("cell", { name: "成功" })).toBeVisible();
  await expect(table.getByRole("columnheader")).toHaveCount(2);
  expect(state.sources).toBe(0);
  await page.setViewportSize({ width: 360, height: 780 });
  await page.emulateMedia({ colorScheme: "dark" });
  await page.getByRole("button", { name: "显示来源网段" }).click();
  await expect(table.getByRole("cell", { name: "192.0.2.0/24" })).toBeVisible();
  await expect(table.getByRole("columnheader")).toHaveCount(3);
  expect(
    await table.evaluate(
      // 表格本身及网段列均应在屏幕内完整可见。
      (node) =>
        node.getBoundingClientRect().right <= innerWidth && node.scrollWidth <= node.clientWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: "隐藏来源网段" }).click();
  await expect(table.getByRole("columnheader")).toHaveCount(2);
  await expect(table.getByText("192.0.2.0/24")).toHaveCount(0);
});
