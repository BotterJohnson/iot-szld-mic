import { expect, test } from "@playwright/test";
import { selectMockPoints } from "./captcha";
import { login, mockGateway } from "./gateway";

// 验证键盘能进入密码框、切换明文，并在关闭菜单后回到原按钮。
test("登录表单和主题菜单支持键盘操作", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await page.getByLabel("用户名", { exact: true }).focus();
  await page.keyboard.press("Tab");
  const password = page.getByLabel("密码", { exact: true });
  await expect(password).toBeFocused();
  await expect(password).toHaveAttribute("type", "password");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "显示密码" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(password).toHaveAttribute("type", "text");
  await page.getByRole("button", { name: "隐藏密码" }).press("Space");
  await expect(password).toHaveAttribute("type", "password");

  const theme = page.getByRole("button", { name: "切换主题" });
  await theme.press("Enter");
  await expect(page.getByRole("menu")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("menu")).toBeHidden();
  await expect(theme).toBeFocused();
});

// 手动主题应覆盖系统设置，切回跟随后无需刷新即可响应系统变化。
test("主题可手动覆盖并重新跟随系统", async ({ page }) => {
  await mockGateway(page);
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/login");
  const root = page.locator("html");
  const trigger = page.getByRole("button", { name: "切换主题" });
  await trigger.click();
  await page.getByRole("menuitemradio", { name: "深色" }).click();
  await expect(root).toHaveCSS("color-scheme", "dark");
  await page.emulateMedia({ colorScheme: "dark" });
  await trigger.click();
  await page.getByRole("menuitemradio", { name: "浅色" }).click();
  await expect(root).toHaveCSS("color-scheme", "light");
  await trigger.click();
  await page.getByRole("menuitemradio", { name: "跟随系统" }).click();
  await expect(root).toHaveCSS("color-scheme", "dark");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(root).toHaveCSS("color-scheme", "light");
});

// 登录失败时只展示可排查的错误提示，清除口令后应允许重试。
test("登录失败显示追踪号，登录成功后刷新恢复会话", async ({ page }) => {
  const state = await mockGateway(page);
  await page.goto("/login");
  await page.getByLabel("用户名", { exact: true }).fill("admin");
  const password = page.getByLabel("密码", { exact: true });
  await password.fill("mock-wrong");
  await password.press("Enter");
  await selectMockPoints(page);
  await expect(page.getByRole("alert")).toContainText("0123456789abcdef0123456789abcdef");
  await expect(page.getByRole("alert")).not.toContainText("mock-wrong");
  await expect(password).toHaveValue("");
  await expect(password).toBeFocused();
  expect(state.submissions).toHaveLength(1);
  await login(page);
  expect(state.challenges).toHaveLength(2);
  expect(state.submissions).toHaveLength(2);
  await page.reload();
  await expect(page.getByRole("button", { name: "用户菜单" })).toBeVisible();
  expect(state.restores).toBeGreaterThan(0);
  expect(page.url()).not.toContain("mock-access");
  const stored = await page.evaluate(
    // 只检查当前测试页面的模拟凭证，确认没有被持久化。
    () => JSON.stringify([localStorage, sessionStorage, document.cookie]),
  );
  expect(stored).not.toMatch(/mock-(access|pass|admin)/);
});
