import { expect, type Page, test } from "@playwright/test";
import { identityGateway, testUser } from "./identity-gateway";

// 两端故意复用同一大整数编号，只有入口和草稿内容能区分实际提交目标。
async function isolateUsers(page: Page) {
  const { writes } = await identityGateway(page, ["user.read", "user.update", "mini.manage"]);
  const mini = { ...testUser, client: "mini", mobile: "13800000000", displayName: "小程序访客" };
  const path = `/api/v1/identity/users/${testUser.id}`;
  let release!: () => void;
  // 保留响应，直到测试确认忙碌状态下不能关闭正在写入的标签。
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route(
    "/api/v1/identity/**",
    // 补充小程序详情和保存响应，其余请求交给禁止透传的隔离网关。
    async (route) => {
      const request = route.request();
      const { pathname, searchParams } = new URL(request.url());
      const client = searchParams.get("client");
      if (request.headers().authorization !== "Bearer mock-qa") return route.abort();
      const result = { code: 0, message: "成功", traceId: "0123456789abcdef0123456789abcdef" };
      if (request.method() === "GET" && client === "mini") {
        if (pathname === path)
          return route.fulfill({ json: { ...result, data: { user: mini, profile: null } } });
        if (pathname === "/api/v1/identity/users")
          return route.fulfill({ json: { ...result, data: { items: [mini], total: 1 } } });
      }
      if (request.method() !== "PUT" || pathname !== path) return route.fallback();
      writes.push(request);
      await pending;
      const body: { displayName: string } = request.postDataJSON();
      mini.displayName = body.displayName;
      return route.fulfill({ json: { ...result, data: { id: mini.id } } });
    },
  );
  return { writes, release, path };
}

// 键盘进入账号详情和编辑面板，检查只有当前浮层可见且焦点能进入输入框。
async function edit(page: Page, name: string, draft: string) {
  await page.getByRole("button", { name, exact: true }).press("Enter");
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "编辑资料" }).press("Enter");
  await expect(page.getByRole("button", { name: "点击遮罩收起" })).toHaveCount(1);
  await expect(dialog.getByRole("heading", { name: "编辑资料" })).toBeFocused();
  const field = dialog.getByLabel("显示名称");
  await expect(field).toHaveValue(name);
  await field.fill(draft);
  await field.press("Tab");
  await expect(dialog.getByLabel("用户名")).toBeFocused();
}

// 同时保留两个同编号账号的编辑浮层，保存小程序资料不得触发后台 Web 表单。
test("同编号账号跨标签独立编辑，忙时不能关闭，保存只提交当前入口", async ({ page }) => {
  const { writes, release, path } = await isolateUsers(page);
  await page.goto("/identity/users");
  const tabs = page.getByRole("tablist", { name: "已打开的页面" });
  const web = tabs.getByRole("tab", { name: "用户管理", exact: true });
  const mini = tabs.getByRole("tab", { name: "小程序用户", exact: true });
  await page.getByRole("link", { name: "小程序用户", exact: true }).click();
  await expect(mini).toHaveAttribute("aria-selected", "true");
  await web.click();
  await edit(page, testUser.displayName, "后台未保存");
  await mini.click();
  await edit(page, "小程序访客", "小程序已修改");
  const dialog = page.getByRole("dialog");
  const save = dialog.getByRole("button", { name: "保存修改" });
  // 若忙碌期间误弹丢弃确认，主动确认以免浏览器自动取消掩盖问题。
  page.on("dialog", async (prompt) => {
    await prompt.accept();
  });
  try {
    await save.press("Enter");
    await expect
      .poll(
        // 等待浏览器真正发出写请求，再检查目标与内容。
        () => writes.length,
      )
      .toBe(1);
    expect(writes[0]?.method()).toBe("PUT");
    expect(writes[0]?.url()).toBe(new URL(path, page.url()).href);
    expect(writes[0]?.postDataJSON()).toEqual({
      client: "mini",
      username: testUser.username,
      displayName: "小程序已修改",
    });
    await expect(save).toBeDisabled();
    await expect(page.getByRole("button", { name: "点击遮罩收起" })).toBeDisabled();
    await dialog.getByRole("heading", { name: "编辑资料" }).press("Escape");
    await expect(dialog.getByLabel("显示名称")).toHaveValue("小程序已修改");
    await mini.press("Delete");
    await expect(mini).toHaveAttribute("aria-selected", "true");
    const close = page.getByRole("button", { name: "关闭小程序用户", exact: true });
    if (await close.isEnabled()) await close.click();
    await expect(mini).toHaveAttribute("aria-selected", "true");
    await expect(save).toBeDisabled();
  } finally {
    release();
  }
  await expect(dialog.getByRole("button", { name: "编辑资料" })).toBeVisible();
  await web.click();
  await expect(dialog.getByLabel("显示名称")).toHaveValue("后台未保存");
  await expect(page.getByRole("button", { name: "点击遮罩收起" })).toHaveCount(1);
  expect(writes).toHaveLength(1);
});
