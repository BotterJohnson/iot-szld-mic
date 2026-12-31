import { expect, type Request, test } from "@playwright/test";
import { login, mockGateway } from "./gateway";
import { identityGateway } from "./identity-gateway";
import { workspaceGateway } from "./workspace-tabs-gateway";

// 角色检索词只留在本次页面，重载后按原入口和启停状态查询。
test("角色页恢复小程序入口和状态，不存搜索词", async ({ page }) => {
  const { reads } = await identityGateway(page, ["role.read", "mini.manage"], true);
  await page.goto("/identity/roles");
  const client = page.getByRole("tabpanel").getByRole("button", { name: "小程序", exact: true });
  await client.click();
  const status = page.getByLabel("角色状态");
  await status.selectOption("enabled");
  const keyword = page.getByPlaceholder("搜索角色名称或编码");
  await keyword.fill("不应存储的角色名称");
  await expect(page.getByText("没有符合条件的角色")).toBeVisible();
  expect(
    await page.evaluate(
      // 除了页面文本，还要检查浏览器内的持久化边界。
      () => JSON.stringify([sessionStorage, localStorage]),
    ),
  ).not.toContain("不应存储的角色名称");
  reads.length = 0;
  await page.reload();
  await expect(client).toHaveAttribute("aria-pressed", "true");
  await expect(status).toHaveValue("enabled");
  await expect(keyword).toHaveValue("");
  await expect(page.getByText("区域巡检")).toBeVisible();
  expect(reads).not.toContain("web/roles");
});

// 两页同名匹配模拟搜索结果，刷新时应只带状态访问未搜索的第一页。
test("账号查询词和搜索结果的第二页不跨刷新恢复", async ({ page }) => {
  await workspaceGateway(page);
  await page.goto("/identity/users");
  const status = page.getByRole("combobox", { name: "账号状态" });
  await status.selectOption({ label: "已禁用" });
  await expect(page.getByText("1 / 2")).toBeVisible();
  const input = page.getByPlaceholder("搜索显示名称、用户名或手机号");
  const term = "成员";
  const searched = page.waitForRequest(
    // 独立确认当前检索确实发出，不依赖防抖时长。
    (request) => new URL(request.url()).searchParams.get("keyword") === term,
  );
  await input.fill(term);
  await searched;
  await page.getByRole("button", { name: "下一页" }).click();
  await expect(page.getByText("2 / 2")).toBeVisible();
  expect(
    await page.evaluate(
      // 关键字不得出现在任何浏览器存储中。
      () => JSON.stringify([sessionStorage, localStorage]),
    ),
  ).not.toContain(term);
  await page.reload();
  await expect(input).toHaveValue("");
  await expect(status.locator("option:checked")).toHaveText("已禁用");
  await expect(page.getByText("1 / 2")).toBeVisible();
});

// 不同字典页拥有各自的入口偏好，不能将上次搜索带回。
for (const [slug, permission, placeholder] of [
  ["groups", "group.read", "搜索组名或编码"],
  ["menus", "menu.read", "搜索标题、编码或路由"],
  ["permissions", "permission.read", "搜索名称、资源或动作编码"],
] as const) {
  // 分别验证三处可切换客户端但不分页的管理列表。
  test(`${slug} 只恢复仍有访问权限的客户端`, async ({ page }) => {
    const { reads } = await identityGateway(page, [permission, "mini.manage"]);
    await page.goto(`/identity/${slug}`);
    const mini = page.getByRole("tabpanel").getByRole("button", { name: "小程序", exact: true });
    await mini.click();
    const input = page.getByPlaceholder(placeholder);
    await input.fill("不应保存的搜索词");
    await page.reload();
    await expect(mini).toHaveAttribute("aria-pressed", "true");
    await expect(input).toHaveValue("");
    expect(reads).toContain(`mini/${slug}`);
  });
}

// 使用可控浏览器时间，先连续切换，再显式刷新，最后在过期后返回。
test("用户组和角色快速切换不重查，显式刷新与过期回查独立生效", async ({ page }) => {
  const now = Date.now();
  await page.clock.setFixedTime(now);
  const { reads } = await identityGateway(page, ["group.read", "role.read"], true);
  await page.goto("/identity/groups");
  const group = page.getByText("设备支持", { exact: true });
  const role = page.getByText("区域巡检", { exact: true });
  await expect(group).toBeVisible();
  await page.getByRole("link", { name: "角色管理", exact: true }).click();
  await expect(role).toBeVisible();
  const groups = page.getByRole("link", { name: "用户组", exact: true });
  const roles = page.getByRole("link", { name: "角色管理", exact: true });
  reads.length = 0;
  for (let index = 0; index < 2; index++) {
    await groups.click();
    await expect(group).toBeVisible();
    await roles.click();
    await expect(role).toBeVisible();
  }
  expect(reads).toEqual([]);
  await page.getByRole("button", { name: "刷新", exact: true }).click();
  await expect
    .poll(
      // 主动刷新仅重查当前角色列表。
      () => reads.slice(),
    )
    .toEqual(["web/roles"]);
  await page.clock.setFixedTime(now + 10000);
  await groups.click();
  await expect(group).toBeVisible();
  await expect
    .poll(
      // 长时间停留后切回，后台角色列表不应被同时重查。
      () => reads.slice(),
    )
    .toEqual(["web/roles", "web/groups"]);
});

// 普通浏览器重新获得前台时，后台的来源网段查询不得再次发出。
test("登录记录在后台暂停读取，返回后复核过期来源", async ({ page }) => {
  const state = await mockGateway(page);
  await page.clock.install();
  await page.goto("/login");
  await login(page);
  await page.getByRole("link", { name: "登录记录", exact: true }).click();
  await page.getByRole("button", { name: "显示来源网段" }).click();
  const net = page.getByText("192.0.2.0/24");
  await expect(net).toBeVisible();
  const before = state.sources;
  await page.getByRole("link", { name: "个人主页", exact: true }).click();
  await expect(net).toBeHidden();
  await page.clock.fastForward(10000);
  const check = page.waitForResponse(
    // 等待实际权限复核完成后再核对后台请求数量。
    (response) => new URL(response.url()).pathname === "/api/v1/account/me",
  );
  await page.evaluate(
    // 触发工作区可见事件，不抢占真实浏览器焦点。
    () => document.dispatchEvent(new Event("visibilitychange")),
  );
  await check;
  expect(state.sources).toBe(before);
  await page.getByRole("link", { name: "登录记录", exact: true }).click();
  await expect(net).toBeVisible();
  await expect
    .poll(
      // 来源开关留在本标签中，回到前台只请求一次当前来源列表。
      () => state.sources,
    )
    .toBe(before + 1);
});

// 详情与预览表单回到前台时，保留用户输入，不自动再次发送权限预览。
test("切换标签不会重放权限预览，保存资料后立即读取新详情", async ({ page }) => {
  const { writes } = await identityGateway(
    page,
    ["group.read", "user.read", "user.update", "permission.preview"],
    true,
  );
  let previews = 0;
  await page.route(
    "/api/v1/identity/permission-preview",
    // 记录每次预览动作，返回合法的无授权结论。
    (route) => {
      previews++;
      return route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: {
            allowed: false,
            reasonCode: "no_effective_role",
            roles: [],
            readableFields: [],
            writableFields: [],
          },
        },
      });
    },
  );
  await page.goto("/identity/groups");
  await page.getByRole("link", { name: "用户管理", exact: true }).click();
  await page.getByRole("button", { name: "巡检人员" }).click();
  await page.getByRole("button", { name: "权限预览" }).click();
  const action = page.getByLabel("待核验动作");
  await action.fill("account.view");
  await page.getByRole("button", { name: "核验权限", exact: true }).click();
  const result = page.getByText("no_effective_role");
  await expect(result).toBeVisible();
  await page.getByRole("tab", { name: "用户组", exact: true }).click();
  await expect(result).toBeHidden();
  await page.evaluate(
    // 在非活动标签仍挂载时模拟网络恢复，预览不可被自动重发。
    () => {
      window.dispatchEvent(new Event("offline"));
      window.dispatchEvent(new Event("online"));
    },
  );
  await page.getByRole("tab", { name: "用户管理", exact: true }).click();
  await expect(result).toBeVisible();
  await expect(action).toHaveValue("account.view");
  expect(previews).toBe(1);
  await page.getByRole("button", { name: "关闭面板" }).click();
  await page.getByRole("button", { name: "编辑资料" }).click();
  await page.getByLabel("显示名称", { exact: true }).fill("新的显示名称");
  await page.getByRole("button", { name: "保存修改" }).click();
  await expect(page.getByRole("dialog").getByText("新的显示名称")).toBeVisible();
  expect(writes).toHaveLength(1);
});

// 个人资料变化与角色权限变化分开处理，未撤权时保留原编辑内容。
test("本人显示名变化时不丢失正在编写的用户资料", async ({ page }) => {
  const permissions = ["group.read", "user.read", "user.update"];
  const { writes, profile } = await identityGateway(page, permissions, true);
  await page.goto("/identity/groups");
  await page.getByRole("link", { name: "用户管理", exact: true }).click();
  await page.getByRole("button", { name: "巡检人员" }).click();
  await page.getByRole("button", { name: "编辑资料" }).click();
  const name = page.getByLabel("显示名称", { exact: true });
  await name.fill("未保存的资料草稿");
  await page.getByRole("tab", { name: "用户组", exact: true }).click();
  profile.displayName = "更新后的管理员";
  await page.evaluate(
    // 页面重新可见时复核当前身份。
    () => document.dispatchEvent(new Event("visibilitychange")),
  );
  // 侧栏和窄屏顶栏共用账号入口，仅检查当前可访问入口中实际显示的名称。
  await expect(
    page.getByRole("button", { name: "用户菜单" }).getByText("更新后的管理员", { exact: true }),
  ).toBeVisible();
  await page.getByRole("tab", { name: "用户管理", exact: true }).click();
  await expect(name).toHaveValue("未保存的资料草稿");
  expect(writes).toHaveLength(0);
});

for (const title of ["角色管理", "用户组"] as const) {
  // 阻塞角色目录的首个请求，让后台翻页与回到前台后的重新取数可区分。
  test(`${title}角色分页读取切走即停，返回后重新读取完整列表`, async ({ page }) => {
    const assignment = title === "用户组";
    await identityGateway(page, ["group.read", "role.read", "mini.manage", "role.assign"], true);
    if (assignment)
      await page.route(
        "/api/v1/identity/groups/18/roles?*",
        // 小程序组尚无直授角色，已有绑定与候选目录独立加载。
        (route) =>
          route.fulfill({
            json: {
              code: 0,
              message: "成功",
              traceId: "0123456789abcdef0123456789abcdef",
              data: { items: [] },
            },
          }),
      );
    const pages: number[] = [];
    let first: Request | undefined;
    let aborted = false;
    let release!: () => void;
    const pending = new Promise<void>(
      // 直到已经进入用户组再允许角色目录响应。
      (resolve) => {
        release = resolve;
      },
    );
    page.on(
      "requestfailed",
      // 严格模式可能试挂载，只记录最近一轮首屏请求的结果。
      (request) => {
        if (request === first) aborted = true;
      },
    );
    await page.route(
      "/api/v1/identity/roles?*",
      // 第一页完整返回一百条，另留一条验证实际翻页。
      async (route) => {
        const request = route.request();
        if (new URL(request.url()).searchParams.get("client") !== "mini") return route.fallback();
        const current = Number(new URL(request.url()).searchParams.get("page"));
        pages.push(current);
        if (current === 1) {
          first = request;
          aborted = false;
          await pending;
        }
        const items = Array.from(
          { length: current === 1 ? 100 : 1 },
          // 返回跨页不重复的有效角色编号。
          (_, index) => {
            const id = String((current - 1) * 100 + index + 1);
            return {
              id,
              client: "mini",
              code: `role_${id}`,
              name: `巡检角色 ${id}`,
              enabled: true,
              deviceScope: "none",
            };
          },
        );
        await route.fulfill({
          json: {
            code: 0,
            message: "成功",
            traceId: "0123456789abcdef0123456789abcdef",
            data: { items, total: 101 },
          },
        });
      },
    );
    try {
      await page.goto(assignment ? "/identity/groups" : "/identity/roles");
      await expect(page.getByText(assignment ? "设备支持" : "区域巡检")).toBeVisible();
      await page.getByRole("tabpanel").getByRole("button", { name: "小程序", exact: true }).click();
      if (assignment) await page.getByRole("button", { name: "角色", exact: true }).click();
      await expect
        .poll(
          // 确认角色列表已进入读取，再触发切换。
          () => pages.length,
        )
        .toBeGreaterThan(0);
      await page
        .getByRole("link", { name: assignment ? "角色管理" : "用户组", exact: true })
        .click();
      await expect(
        page.getByText(assignment ? "区域巡检" : "设备支持", { exact: true }),
      ).toBeVisible();
    } finally {
      release();
    }
    await expect
      .poll(
        // 等待明确的取消事件或错误的第二页请求，不使用固定延时。
        () => aborted || pages.includes(2),
      )
      .toBe(true);
    expect(pages).not.toContain(2);
    await page.getByRole("tab", { name: title, exact: true }).click();
    const firstRole = assignment
      ? page.getByRole("checkbox", { name: /巡检角色 1\s*role_1$/ })
      : page.getByText("巡检角色 1", { exact: true });
    await expect(firstRole).toBeVisible();
    expect(pages.slice(-2)).toEqual([1, 2]);
  });
}

// 模拟写入确认时已切往其他标签，结果应保留，后台不立即请求列表和详情。
test("资料写入期间切走不打断提交，返回后更新列表和详情", async ({ page }) => {
  const { reads, writes } = await identityGateway(
    page,
    ["group.read", "user.read", "user.update"],
    true,
  );
  let release!: () => void;
  const pending = new Promise<void>(
    // 手动控制写入何时完成，明确模拟后台回执。
    (resolve) => {
      release = resolve;
    },
  );
  await page.route(
    "/api/v1/identity/users/9007199254740993",
    // 只有资料修改延迟，其他请求均由隔离网关立即应答。
    async (route) => {
      if (route.request().method() === "PUT") await pending;
      await route.fallback();
    },
  );
  await page.goto("/identity/groups");
  await page.getByRole("link", { name: "用户管理", exact: true }).click();
  await page.getByRole("button", { name: "巡检人员" }).click();
  await page.getByRole("button", { name: "编辑资料" }).click();
  await page.getByLabel("显示名称", { exact: true }).fill("调整后的显示名称");
  const sent = page.waitForRequest(
    // 确认提交确实已经开始。
    (request) => request.method() === "PUT",
  );
  try {
    await page.getByRole("button", { name: "保存修改" }).click();
    await sent;
    await page.getByRole("tab", { name: "用户组", exact: true }).click();
    await expect(page.getByText("设备支持", { exact: true })).toBeVisible();
    reads.length = 0;
  } finally {
    release();
  }
  await expect(page.getByText("用户资料已更新。")).toHaveCount(1);
  expect(reads).toEqual([]);
  await page.getByRole("tab", { name: "用户管理", exact: true }).click();
  await expect(page.getByRole("dialog").getByText("调整后的显示名称")).toBeVisible();
  await expect(page.locator("tr[aria-selected=true]")).toHaveCount(1);
  await page.getByRole("button", { name: "关闭面板" }).click();
  await expect(page.locator("tr[aria-selected=true]")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "调整后的显示名称", exact: true })).toBeVisible();
  expect(writes).toHaveLength(1);
});
