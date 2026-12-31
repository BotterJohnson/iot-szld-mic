import { expect, type Page, test } from "@playwright/test";
import { login, mockGateway } from "./gateway";
import { entries, identityGateway } from "./identity-gateway";

// 只在工作区标签栏内定位，避免误选业务页面的同名标签。
function strip(page: Page) {
  return page.getByRole("tablist", { name: "已打开的页面" });
}

// 标题精确匹配，区分用户管理和小程序用户。
function tab(page: Page, name: string) {
  return strip(page).getByRole("tab", { name, exact: true });
}

// 首页只有授权时固定，即使批量关闭或中键点击也不移除。
test("授权的个人主页固定，关闭全部后仍然可用", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await login(page);
  const home = tab(page, "个人主页");
  await expect(home).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("button", { name: "关闭个人主页" })).toHaveCount(0);
  await page.getByRole("link", { name: "登录记录" }).click();
  const records = tab(page, "登录记录");
  await expect(records).toHaveAttribute("aria-selected", "true");
  await home.click({ button: "middle" });
  await expect(home).toBeVisible();
  await records.click({ button: "right" });
  await page.getByRole("menuitem", { name: "关闭全部", exact: true }).click();
  await expect(strip(page).getByRole("tab")).toHaveCount(1);
  await expect(home).toHaveAttribute("aria-selected", "true");
  await expect(page).toHaveURL("/account");
});

// 复用管理端拦截器，当前账号只拥有管理页权限，没有个人主页。
async function openPages(page: Page, count = 3) {
  const state = await identityGateway(
    page,
    entries.map(
      // 仅授予打开各页面的读取动作。
      (entry) => entry[2],
    ),
  );
  await page.goto("/identity/users");
  await expect(tab(page, "用户管理")).toHaveAttribute("aria-selected", "true");
  await expect(tab(page, "个人主页")).toHaveCount(0);
  for (const [, title] of entries.slice(1, count)) await visit(page, title);
  return state;
}

// 从侧栏进入，等待路由和激活状态同步再进行下一次交互。
async function visit(page: Page, title: string) {
  await page.getByRole("link", { name: title, exact: true }).click();
  await expect(tab(page, title)).toHaveAttribute("aria-selected", "true");
}

// 逐项核对顺序和数量，避免只检查标签存在而漏掉误关闭或拖动失败。
async function order(page: Page, ...names: string[]) {
  const tabs = strip(page).getByRole("tab");
  await expect(tabs).toHaveCount(names.length);
  for (const [index, name] of names.entries())
    await expect(tabs.nth(index)).toHaveAttribute("aria-label", name);
}

// 通过浏览器真实右键发起操作，确保目标是点击的标签。
async function menu(page: Page, title: string, action: string) {
  await tab(page, title).click({ button: "right" });
  await page.getByRole("menuitem", { name: action, exact: true }).click();
}

// 左右批量关闭按目标位置执行，刷新只重查业务页，不触发写入或丢失标签。
test("右键刷新并按标签位置关闭左侧、右侧及其他页面", async ({ page }) => {
  const state = await openPages(page);
  await expect(page.getByText("暂无角色", { exact: false })).toBeVisible();
  const reads = state.reads.length;
  await menu(page, "角色管理", "刷新");
  await expect
    .poll(
      // 等待浏览器向网关发起新的角色查询。
      () => state.reads.slice(reads),
    )
    .toContain("web/roles");
  await order(page, "用户管理", "用户组", "角色管理");
  await menu(page, "用户组", "关闭左侧");
  await order(page, "用户组", "角色管理");
  await visit(page, "用户管理");
  await menu(page, "角色管理", "关闭右侧");
  await order(page, "用户组", "角色管理");
  await visit(page, "用户管理");
  await menu(page, "角色管理", "关闭其他");
  await order(page, "角色管理");
  await expect(page).toHaveURL("/identity/roles");
  expect(state.writes).toEqual([]);
});

// 关闭后台页面时保留当前路由，中键关闭前台页面时显示剩余页面。
test("关闭按钮和鼠标中键分别关闭后台与当前标签", async ({ page }) => {
  await openPages(page);
  await page.getByRole("button", { name: "关闭用户组", exact: true }).click();
  await order(page, "用户管理", "角色管理");
  await expect(page).toHaveURL("/identity/roles");
  await tab(page, "角色管理").click({ button: "middle" });
  await order(page, "用户管理");
  await expect(page).toHaveURL("/identity/users");
});

// 拖过目标标签中点后释放，随后用键盘在新顺序上导航和调整位置。
test("拖动排序后支持键盘切换、调整位置、菜单和删除", async ({ page }) => {
  await openPages(page);
  const users = tab(page, "用户管理");
  const roles = tab(page, "角色管理");
  const target = await roles.boundingBox();
  if (!target) throw Error("目标标签不可见");
  await users.dragTo(roles, {
    targetPosition: { x: Math.floor(target.width * 0.8), y: Math.floor(target.height / 2) },
  });
  await order(page, "用户组", "角色管理", "用户管理");
  await users.focus();
  await page.keyboard.press("Home");
  await expect(tab(page, "用户组")).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("ArrowRight");
  await expect(roles).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("End");
  await expect(users).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("ArrowLeft");
  await expect(roles).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Control+Shift+ArrowLeft");
  await order(page, "角色管理", "用户组", "用户管理");
  await page.keyboard.press("Control+Shift+ArrowRight");
  await order(page, "用户组", "角色管理", "用户管理");
  await page.keyboard.press("Shift+F10");
  await expect(page.getByRole("menuitem", { name: "关闭", exact: true })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(roles).toBeFocused();
  await page.keyboard.press("Delete");
  await order(page, "用户组", "用户管理");
});

// 六个标签在窄屏需横向滚动，定位活动标签时不能把工作区一起撑宽。
test("窄屏跟随激活位置，切换深浅色并遵循减少动效设置", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await openPages(page, 6);
  const first = tab(page, "用户管理");
  const last = tab(page, "小程序用户");
  await expect(last).toHaveCSS("color-scheme", "light");
  await page.setViewportSize({ width: 375, height: 812 });
  await expect(last).toBeInViewport({ ratio: 0.95 });
  await expect(first).not.toBeInViewport();
  await last.press("Home");
  await expect(first).toHaveAttribute("aria-selected", "true");
  await expect(first).toBeInViewport({ ratio: 0.95 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await expect(first).toHaveCSS("color-scheme", "dark");
  await first.press("End");
  await expect(last).toBeInViewport({ ratio: 0.95 });
  const duration = await last.evaluate(
    // 动效时长允许为兼容动画事件保留极短过渡。
    (el) =>
      Math.max(
        parseFloat(getComputedStyle(el).animationDuration),
        parseFloat(getComputedStyle(el).transitionDuration),
      ),
  );
  expect(duration).toBeLessThanOrEqual(0.001);
  expect(
    await page.evaluate(
      // 只允许标签栏内部滚动。
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: "标签页操作" }).click();
  await expect(page.getByRole("menuitem", { name: "刷新", exact: true })).toBeInViewport();
});
