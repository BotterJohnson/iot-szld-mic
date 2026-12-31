import { expect, type Page, test } from "@playwright/test";
import { login, logout, mockGateway } from "./gateway";
import { identityGateway, testUser } from "./identity-gateway";
import { workspaceGateway } from "./workspace-tabs-gateway";

// 同账号重新登录仍应从首页开始，不能恢复主动退出前的工作区。
test("主动退出后同一账号重新登录不恢复旧标签", async ({ page }) => {
  const state = await mockGateway(page);
  await page.goto("/login");
  await login(page);
  await page.getByRole("link", { name: "登录记录", exact: true }).click();
  const records = page.getByRole("tab", { name: "登录记录", exact: true });
  await expect(records).toHaveAttribute("aria-selected", "true");
  const title = page.getByText("我的登录记录", { exact: true });
  await expect(title).toBeVisible();
  await logout(page);
  expect(state.logouts).toBe(1);
  // 退出必须移除旧记录所在文档节点，隐藏面板不算通过。
  await expect(title).toHaveCount(0);
  await login(page);
  await expect(page.getByRole("tab", { name: "个人主页", exact: true })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await expect(records).toHaveCount(0);
  await expect(page.getByRole("link", { name: "登录记录", exact: true })).toBeVisible();
});

// 从地址和侧栏重复打开同一路由，已存在的标签应直接激活。
test("工作区按页面去重并随当前标签同步地址", async ({ page }) => {
  await identityGateway(page, ["user.read", "group.read"]);
  await page.goto("/identity/users");
  const users = page.getByRole("tab", { name: "用户管理", exact: true });
  const groups = page.getByRole("tab", { name: "用户组", exact: true });
  await expect(users).toHaveAttribute("aria-selected", "true");
  await page.getByRole("link", { name: "用户组", exact: true }).click();
  await expect(groups).toHaveAttribute("aria-selected", "true");
  await page.getByRole("link", { name: "用户管理", exact: true }).click();
  await expect(users).toHaveAttribute("aria-selected", "true");
  await expect(page.getByRole("tab")).toHaveCount(2);
  await groups.click();
  await expect(page).toHaveURL("/identity/groups");
  await expect(page.getByText("暂无用户组")).toBeVisible();
});

// 通过状态和分页选择第二页中的固定目标，确保第一屏不可能直接看到它。
async function secondPage(page: Page) {
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.goto("/identity/users");
  await page.getByRole("combobox", { name: "账号状态" }).selectOption({ label: "已启用" });
  await expect(page.getByText("1 / 2")).toBeVisible();
  await page.getByRole("button", { name: "下一页" }).click();
  await expect(page.getByText("2 / 2")).toBeVisible();
  const user = page.getByRole("button", { name: testUser.displayName, exact: true });
  await user.scrollIntoViewIfNeeded();
  return user;
}

// 切走时必须让出原抽屉；切回来仍定位同一条记录、同一页与同一可视位置。
test("切换页签保留用户筛选、第二页滚动位置和详情", async ({ page }) => {
  const state = await workspaceGateway(page);
  const user = await secondPage(page);
  const before = await user.boundingBox();
  await user.click();
  const detail = page.getByRole("dialog", { name: "用户详情" });
  await expect(detail.getByText(testUser.username)).toBeVisible();
  const home = page.getByRole("tab", { name: "个人主页", exact: true });
  await home.click();
  await expect(detail).toBeHidden();
  await expect(page).toHaveURL("/account");
  await page.getByRole("tab", { name: "用户管理", exact: true }).click();
  await expect(detail.getByText(testUser.username)).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(detail).toBeHidden();
  await expect(
    page.getByRole("combobox", { name: "账号状态" }).locator("option:checked"),
  ).toHaveText("已启用");
  await expect(page.getByText("2 / 2")).toBeVisible();
  await expect(user).toBeInViewport();
  expect((await user.boundingBox())?.y).toBeCloseTo(before?.y ?? -1, 0);
  expect(state.writes).toHaveLength(0);
});

// 关闭脏页签时先取消，再确认丢弃，始终不能向网关提交草稿。
test("关闭未保存的账号编辑时可取消或确认放弃", async ({ page }) => {
  const state = await workspaceGateway(page);
  await (await secondPage(page)).click();
  const panel = page.getByRole("dialog");
  await panel.getByRole("button", { name: "编辑资料" }).click();
  const field = panel.getByLabel("显示名称");
  await field.fill("尚未提交的称呼");
  const prompts: string[] = [];
  page.on(
    "dialog",
    // 第一次拒绝，第二次同意，记录浏览器真实弹出的确认类型。
    async (dialog) => {
      prompts.push(dialog.type());
      if (prompts.length === 1) await dialog.dismiss();
      else await dialog.accept();
    },
  );
  const close = page.getByRole("button", { name: "关闭用户管理", exact: true });
  await close.click();
  await expect(field).toHaveValue("尚未提交的称呼");
  expect(prompts).toEqual(["confirm"]);
  await close.click();
  await expect(page.getByRole("tab", { name: "用户管理", exact: true })).toHaveCount(0);
  await expect(panel).toBeHidden();
  expect(prompts).toEqual(["confirm", "confirm"]);
  expect(state.writes).toHaveLength(0);
});

// 重载后按恢复出的账号权限恢复页签和普通选择，不应重放用户写入。
test("刷新浏览器保留后台页签的普通筛选和页码", async ({ page }) => {
  const state = await workspaceGateway(page);
  await secondPage(page);
  await page.getByRole("link", { name: "用户组", exact: true }).click();
  await expect(page.getByText("暂无用户组")).toBeVisible();
  await page.reload();
  await expect(page.getByRole("tab", { name: "用户组", exact: true })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await page.getByRole("tab", { name: "用户管理", exact: true }).click();
  await expect(
    page.getByRole("combobox", { name: "账号状态" }).locator("option:checked"),
  ).toHaveText("已启用");
  await expect(page.getByText("2 / 2")).toBeVisible();
  await expect(page.getByRole("button", { name: testUser.displayName, exact: true })).toBeVisible();
  expect(state.writes).toHaveLength(0);
});

// 刷新主页获取最新权限，后台标签被撤销后不能再通过浏览器重载打开。
test("撤销页面权限后移除后台标签并保留仍有权的页面", async ({ page }) => {
  const state = await workspaceGateway(page);
  await page.goto("/identity/users");
  const users = page.getByRole("tab", { name: "用户管理", exact: true });
  await expect(users).toBeVisible();
  const member = page.getByText("成员1", { exact: true });
  await expect(member).toBeVisible();
  await page.getByRole("link", { name: "用户组", exact: true }).click();
  const groups = page.getByRole("tab", { name: "用户组", exact: true });
  await expect(groups).toBeVisible();
  await page.getByRole("tab", { name: "个人主页", exact: true }).click();
  state.usersAllowed = false;
  await page.getByRole("button", { name: "刷新", exact: true }).click();
  await expect(users).toHaveCount(0);
  // 失去页面权限时即使原面板已隐藏也必须删除用户数据。
  await expect(member).toHaveCount(0);
  await expect(page.getByRole("link", { name: "用户管理", exact: true })).toHaveCount(0);
  await expect(groups).toBeVisible();
  await page.reload();
  await expect(groups).toBeVisible();
  await expect(users).toHaveCount(0);
});
