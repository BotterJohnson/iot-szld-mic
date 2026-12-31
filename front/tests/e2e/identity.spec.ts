import { expect, test } from "@playwright/test";
import { entries, identityGateway, testUser } from "./identity-gateway";

// 授权与编辑操作同时出现时，四字名称最多折为两行，表格横滚不影响整个工作区。
test("窄屏多操作表格保留可读的名称与编码", async ({ page }) => {
  await identityGateway(
    page,
    [
      "role.read",
      "role.update",
      "role.status",
      "role.delete",
      "device_scope.read",
      "field_scope.read",
      "menu.read",
      "menu.update",
      "menu.grant",
      "menu.status",
      "permission.read",
      "group.read",
      "group.members",
      "group.update",
      "group.status",
    ],
    true,
  );
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/identity/roles");
  for (const [slug, title, name] of [
    ["roles", "角色管理", "区域巡检"],
    ["menus", "菜单管理", "巡检管理"],
    ["groups", "用户组", "设备支持"],
  ] as const) {
    if (slug !== "roles") {
      await page.getByRole("button", { name: "打开导航" }).click();
      await page.getByRole("dialog").getByRole("link", { name: title, exact: true }).click();
      await expect(page.getByRole("dialog")).toBeHidden();
    }
    await expect(page).toHaveURL(`/identity/${slug}`);
    const table = page.getByRole("table");
    for (const text of [name, "inspector"]) {
      const cell = table.getByText(text, { exact: true });
      await expect(cell).toBeVisible();
      const lines = await cell.evaluate(
        // 读取渲染后的文字行数，避免绑定字号、表格列宽或具体样式。
        (element) => {
          const range = document.createRange();
          range.selectNodeContents(element);
          return range.getClientRects().length;
        },
      );
      expect(lines, title + text).toBeLessThanOrEqual(2);
    }
    expect(
      await page.evaluate(
        // 表格内部可以滚动，页面本身必须适配窄屏。
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  }
});

// 旧状态查询仍在等待响应时，点击另一筛选应取消旧请求并保留最后一次选择。
test("用户快速改筛选时取消未完成的禁用查询", async ({ page }) => {
  await identityGateway(page, ["user.read"]);
  let release!: () => void;
  const pending = new Promise<void>(
    // 用手动释放替代固定延时，避免慢机器上因计时误判取消结果。
    (resolve) => {
      release = resolve;
    },
  );
  await page.route(
    "/api/v1/identity/users?*",
    // 仅挂起禁用查询，其余请求由隔离网关正常应答。
    async (route) => {
      if (new URL(route.request().url()).searchParams.get("enabled") !== "false")
        return route.fallback();
      await pending;
      return route.abort();
    },
  );
  await page.goto("/identity/users");
  const row = page.getByRole("button", { name: testUser.displayName });
  await expect(row).toBeVisible();
  const disabled = page.waitForRequest(
    // 显式 false 与不传状态应产生不同请求。
    (request) => new URL(request.url()).searchParams.get("enabled") === "false",
  );
  const status = page.getByRole("combobox", { name: "账号状态" });
  await status.selectOption({ label: "已禁用" });
  const obsolete = await disabled;
  const cancelled = page.waitForEvent(
    "requestfailed",
    // 只有刚才挂起的同一请求被取消才计入通过。
    (request) => request === obsolete,
  );
  try {
    await status.selectOption({ label: "已启用" });
    await cancelled;
    await expect(row).toBeVisible();
    await expect(status.locator("option:checked")).toHaveText("已启用");
    await expect(page.getByRole("alert")).toHaveCount(0);
  } finally {
    release();
  }
});

// 从工作区逐个打开首期六个页面，区分入口可见与列表真正读取成功。
test("六个管理入口可达，连续切换后只显示当前客户端的用户", async ({ page }) => {
  const { reads, writes } = await identityGateway(
    page,
    entries.map(
      // 按初始化菜单仅授予读取权限。
      ([, , permission]) => permission,
    ),
  );
  const expected = {
    users: testUser.displayName,
    groups: "暂无用户组",
    roles: "暂无角色",
    menus: "暂无菜单",
    permissions: "暂无动作",
    "mini-users": "小程序访客",
  };
  await page.goto("/identity/users");
  for (const [slug, title] of entries) {
    await page.getByRole("link", { name: title, exact: true }).click();
    await expect(page).toHaveURL(`/identity/${slug}`);
    await expect(page.getByText(expected[slug], { exact: true })).toBeVisible();
    expect(reads).toContain(slug === "mini-users" ? "mini/users" : `web/${slug}`);
  }
  for (const title of ["用户管理", "小程序用户", "用户管理"]) {
    await page.getByRole("link", { name: title, exact: true }).click();
  }
  const current = page.getByRole("main");
  await expect(current).toHaveCount(1);
  await expect(current.getByRole("button", { name: testUser.displayName })).toBeVisible();
  await expect(current.getByText("小程序访客")).toHaveCount(0);
  // 后台保留小程序视图，但隐藏的用户入口不能进入无障碍树或接收焦点。
  const visitor = page.getByText("小程序访客", { exact: true });
  await expect(visitor).toHaveCount(1);
  await expect(visitor).toBeHidden();
  await expect(page.getByRole("button", { name: "小程序访客" })).toHaveCount(0);
  const hiddenButton = page.locator("button").filter({ has: visitor });
  await expect(hiddenButton).toHaveCount(1);
  await hiddenButton.evaluate(
    // 尝试将键盘焦点移至被保留的后台控件。
    (button) => button.focus(),
  );
  await expect(hiddenButton).not.toBeFocused();
  await expect(page).toHaveURL("/identity/users");
  expect(writes).toHaveLength(0);
});

// 多余菜单无法绕过动作校验，直达拒绝时不向网关发送敏感列表请求。
test("仅有用户组权限时隐藏其余入口并拦截越权直达", async ({ page }) => {
  const { reads, writes } = await identityGateway(page, ["group.read"]);
  await page.goto("/identity/users");
  await expect(page.getByRole("heading", { name: "无权访问此页面" })).toBeVisible();
  for (const [, title, action] of entries) {
    const link = page.getByRole("link", { name: title, exact: true });
    if (action === "group.read") await expect(link).toBeVisible();
    else await expect(link).toHaveCount(0);
  }
  await page.getByRole("link", { name: "用户组", exact: true }).click();
  await expect(page.getByText("暂无用户组")).toBeVisible();
  expect(new Set(reads)).toEqual(new Set(["web/groups"]));
  expect(writes).toHaveLength(0);
});

// 通过列表打开详情、仅修改显示名称，再回到列表核对已保存内容。
test("编辑账号保留精确编号，未改手机号和资料时省略这两个字段", async ({ page }) => {
  const { writes } = await identityGateway(page, ["user.read", "user.update"]);
  await page.goto("/identity/users");
  await page.getByRole("button", { name: testUser.displayName }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "编辑资料" }).click();
  await dialog.getByLabel("显示名称").fill("夜班巡检");
  await dialog.getByRole("button", { name: "保存修改" }).click();
  await expect(dialog.getByRole("button", { name: "编辑资料" })).toBeVisible();
  expect(writes).toHaveLength(1);
  expect(writes[0]?.postDataJSON()).toEqual({
    client: "web",
    username: testUser.username,
    displayName: "夜班巡检",
  });
  await page.keyboard.press("Escape");
  await expect(page.getByRole("button", { name: "夜班巡检" })).toBeVisible();
});

// 只读账号在窄屏上也能打开与关闭详情，焦点返回原入口，不能看到写入操作。
test("窄屏用户详情保持键盘焦点和只读权限", async ({ page }) => {
  const { writes } = await identityGateway(page, ["user.read"]);
  await page.setViewportSize({ width: 375, height: 812 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await page.goto("/identity/users");
  const trigger = page.getByRole("button", { name: testUser.displayName });
  await trigger.press("Enter");
  const dialog = page.getByRole("dialog", { name: "用户详情" });
  await expect(dialog.getByText(testUser.username)).toBeVisible();
  await expect(dialog.getByRole("heading", { name: "用户详情" })).toBeFocused();
  await expect(
    dialog.getByRole("button", { name: /编辑资料|禁用账号|重置密码|用户角色/ }),
  ).toHaveCount(0);
  expect(
    await dialog.evaluate(
      // 面板必须落在可视区域内，不要求用户横向滚动才能访问操作。
      (element) =>
        element.getBoundingClientRect().right <= innerWidth &&
        element.getBoundingClientRect().left >= 0,
    ),
  ).toBe(true);
  await page.keyboard.press("Escape");
  await expect(trigger).toBeFocused();
  await expect(page.getByRole("button", { name: /^(新建|新增)用户$/ })).toHaveCount(0);
  expect(
    await page.evaluate(
      // 表格容器可以横向滚动，整个工作台不应超宽。
      () => document.documentElement.scrollWidth - innerWidth,
    ),
  ).toBe(0);
  expect(writes).toHaveLength(0);
});
