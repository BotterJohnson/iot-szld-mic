import { expect, test } from "@playwright/test";
import { login, logout, mockGateway } from "./gateway";

// 默认入口按授权选择，用户主动访问无权页面时仍要明确拒绝。
test("仅获登录记录权限时进入首个获准页面，直达个人主页被拒绝", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await login(page, "records");
  await expect(page.getByRole("heading", { name: "我的登录记录" })).toBeVisible();
  await expect(page).toHaveURL("/account/login-records");
  await expect(page.getByRole("link", { name: "个人主页" })).toHaveCount(0);
  await page.goto("/account");
  await expect(page.getByRole("heading", { name: "无权访问此页面" })).toBeVisible();
  await expect(page.getByRole("link", { name: "个人主页" })).toHaveCount(0);
});

// 桌面折叠不应妨碍切换到窄屏；关闭侧滑面板后键盘焦点回到触发按钮。
test("桌面侧栏、窄屏导航与减少动效", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await login(page);
  const collapse = page.getByRole("button", { name: "收起侧栏" });
  await collapse.click();
  await page.getByRole("button", { name: "展开侧栏" }).click();
  await expect(collapse).toBeVisible();
  await page.setViewportSize({ width: 375, height: 812 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  const open = page.getByRole("button", { name: "打开导航" });
  await open.press("Enter");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("link", { name: "登录记录" })).toBeVisible();
  await expect(dialog.getByRole("button", { name: "关闭导航" })).toBeVisible();
  const duration = await dialog.evaluate(
    // 检查实际生效的 CSS，允许用极短时长完成动画事件。
    (element) =>
      Math.max(
        parseFloat(getComputedStyle(element).animationDuration),
        parseFloat(getComputedStyle(element).transitionDuration),
      ),
  );
  expect(duration).toBeLessThanOrEqual(0.001);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(open).toBeFocused();
  const overflow = await page.evaluate(
    // 页面不能依赖横向滚动才能操作导航。
    () => document.documentElement.scrollWidth > innerWidth,
  );
  expect(overflow).toBe(false);
});

// 同一标签页从高权限切到低权限，检查原账号的可见数据、动作和页面入口均被清除。
test("退出后切换账号，隔离网段、动作权限和直达链接", async ({ page }) => {
  const state = await mockGateway(page);
  await page.goto("/login");
  await login(page);
  const link = page.getByRole("link", { name: "登录记录" });
  const sources = page.getByRole("button", { name: "显示来源网段" });
  const source = page.getByText("192.0.2.0/24");
  await link.click();
  await sources.click();
  await expect(source).toBeVisible();
  await logout(page);
  expect(state.logouts).toBe(1);
  await login(page, "reader");
  await link.click();
  await expect(page.getByRole("button", { name: "刷新" })).toBeVisible();
  await expect(sources).toHaveCount(0);
  await expect(source).toHaveCount(0);
  expect(state.sources).toBe(1);
  await logout(page);
  await login(page, "limited");
  await expect(link).toHaveCount(0);
  await page.goto("/account/login-records");
  await expect(page.getByText("无权访问此页面")).toBeVisible();
  await expect(source).toHaveCount(0);
});

// 已打开的页面也要服从下次请求的权限判定，不能继续展示缓存中的来源信息。
test("撤权后刷新立即隐藏记录和网段，保留登录态", async ({ page }) => {
  const state = await mockGateway(page);
  await page.goto("/login");
  await login(page);
  await page.getByRole("link", { name: "登录记录" }).click();
  await page.getByRole("button", { name: "显示来源网段" }).click();
  await expect(page.getByText("192.0.2.0/24")).toBeVisible();
  state.recordsAllowed = false;
  await page.getByRole("button", { name: "刷新" }).click();
  await expect(page.getByText("无权访问此页面")).toBeVisible();
  await expect(page.getByText("192.0.2.0/24")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "用户菜单" })).toBeVisible();
});

// 令牌和恢复会话同时失效时，下一次受保护请求应返回登录页。
test("会话失效后重新登录", async ({ page }) => {
  const state = await mockGateway(page);
  await page.goto("/login");
  await login(page);
  state.expired = true;
  await page.getByRole("link", { name: "登录记录" }).click();
  await expect(page.getByLabel("用户名", { exact: true })).toBeVisible();
  await login(page, "limited");
  await expect(page.getByRole("link", { name: "登录记录" })).toHaveCount(0);
});
