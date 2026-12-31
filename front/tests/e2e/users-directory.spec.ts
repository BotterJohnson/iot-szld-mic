import { expect, test } from "@playwright/test";
import { identityGateway, testUser } from "./identity-gateway";
import { workspaceGateway } from "./workspace-tabs-gateway";

// 宽屏创建成功后回到右侧资料，此时无需关闭面板也能再次新建。
test("连续新建不会沿用上一个用户的详情", async ({ page }) => {
  await identityGateway(page, ["user.read", "user.create"]);
  let saved = 0;
  await page.route(
    "/api/v1/identity/users**",
    // 首次新建前返回空目录，之后由网关正常提供该账号与详情。
    (route) => {
      const req = route.request();
      if (new URL(req.url()).pathname !== "/api/v1/identity/users") return route.fallback();
      if (req.method() === "POST") saved++;
      else if (saved || req.method() !== "GET") return route.fallback();
      return route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: saved ? { id: testUser.id } : { items: [], total: 0 },
        },
      });
    },
  );
  await page.goto("/identity/users");
  const create = page.getByRole("button", { name: "新建用户", exact: true });
  await create.click();
  const name = page.getByLabel("显示名称", { exact: true });
  await name.fill(testUser.displayName);
  await page.getByLabel("用户名", { exact: true }).fill(testUser.username);
  await page.getByRole("button", { name: "创建用户", exact: true }).click();
  await expect(
    page.getByRole("dialog", { name: "用户详情" }).getByText(testUser.username),
  ).toBeVisible();
  await create.click();
  await expect(name).toHaveValue("");
  expect(saved).toBe(1);
});

// 暂停浏览器计时器，验证检索防抖期间旧账号无法激活，新建草稿不被到期回调关闭。
test("检索尚未生效时禁用旧账号，保留新建草稿", async ({ page }) => {
  const now = Date.now();
  await page.clock.install({ time: now });
  const { reads } = await identityGateway(page, ["user.read", "user.create"]);
  await page.goto("/identity/users");
  const old = page.getByRole("button", { name: testUser.displayName, exact: true });
  await expect(old).toBeVisible();
  await page.clock.pauseAt(now + 60000);
  await page.getByPlaceholder("搜索显示名称、用户名或手机号").fill("新查询");
  await expect(old).toBeDisabled();
  await old.evaluate(
    // 模拟键盘聚焦和鼠标激活，不让自动等待跨过防抖窗口。
    (button: HTMLButtonElement) => {
      button.focus();
      button.click();
    },
  );
  await expect(old).not.toBeFocused();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  expect(reads).not.toContain(`web/users/${testUser.id}`);
  await page.getByRole("button", { name: "新建用户" }).click();
  const field = page.getByLabel("显示名称", { exact: true });
  await field.fill("新建草稿");
  const response = page.waitForResponse(
    // 防抖结束后等待新查询真实到达浏览器模拟网关。
    (reply) => new URL(reply.url()).searchParams.get("keyword") === "新查询",
  );
  await page.clock.fastForward(300);
  await response;
  await expect(field).toHaveValue("新建草稿");
});

// 列表只展示公开字段，明确选择后才查详情。键盘跳行与整行点击使用同一选择逻辑。
test("用户列表不预读详情，键盘切换时联动头像与明细", async ({ page }) => {
  await identityGateway(page, ["user.read"]);
  const users = [
    { ...testUser, id: "15", displayName: "陈嘉", username: "chen", mobile: "13800000123" },
    { ...testUser, id: "16", displayName: "徐宁", username: "xu" },
  ];
  const details: string[] = [];
  const completed: string[] = [];
  page.on(
    "requestfinished",
    // 严格模式会取消首次试挂载，分别核对请求目标和实际完成的详情次数。
    (request) => {
      const match = new URL(request.url()).pathname.match(/^\/api\/v1\/identity\/users\/(\d+)$/);
      if (match?.[1]) completed.push(match[1]);
    },
  );
  await page.route(
    "/api/v1/identity/users**",
    // 独立记录详情读取顺序，头像请求仍由统一模拟网关处理。
    (route) => {
      const url = new URL(route.request().url());
      const id = url.pathname.split("/").at(-1);
      if (route.request().method() !== "GET" || id === "avatar") return route.fallback();
      const user = users.find(
        // 仅返回对应编号的用户，拒绝无效或串号查询。
        (item) => item.id === id,
      );
      if (!user && id !== "users") return route.abort();
      if (user) details.push(user.id);
      return route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: user ? { user, profile: null } : { items: users, total: users.length },
        },
      });
    },
  );
  await page.goto("/identity/users");
  const table = page.getByRole("table", { name: "Web 用户" });
  const first = table.getByRole("button", { name: "陈嘉", exact: true });
  const second = table.getByRole("button", { name: "徐宁", exact: true });
  await expect(first).toBeVisible();
  await expect(table).not.toContainText("13800000123");
  await expect(table.getByText("详情", { exact: true })).toHaveCount(0);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  expect(details).toEqual([]);
  const avatar = first.getByText("陈", { exact: true });
  const inactive = await avatar.evaluate(
    // 比较用户实际看到的首字头像颜色，不依赖内部选中状态。
    (node) => getComputedStyle(node).backgroundImage,
  );
  await first.press("Enter");
  const dialog = page.getByRole("dialog", { name: "用户详情" });
  await expect(dialog.getByText("chen", { exact: true })).toBeVisible();
  await expect(avatar).not.toHaveCSS("background-image", inactive);
  await first.press("ArrowDown");
  await expect(second).toBeFocused();
  await expect(dialog.getByText("xu", { exact: true })).toBeVisible();
  await expect(avatar).toHaveCSS("background-image", inactive);
  expect([...new Set(details)]).toEqual(["15", "16"]);
  expect(completed).toEqual(["15", "16"]);
});

// 入口按钮按已授权菜单显示，两端仍是分别加载、分别保留条件的路由。
test("有权时切换客户端访问独立页面，无权时隐藏入口", async ({ page }) => {
  const { reads, profile } = await identityGateway(page, ["user.read", "mini.manage"]);
  await page.goto("/identity/users");
  const clients = page.getByRole("group", { name: "客户端" });
  await expect(page.getByRole("heading", { level: 1, name: "用户管理" })).toBeVisible();
  await expect(page.getByRole("button", { name: testUser.displayName })).toBeVisible();
  expect(reads).not.toContain("mini/users");
  await clients.getByRole("button", { name: "小程序" }).click();
  await expect(page).toHaveURL("/identity/mini-users");
  await expect(page.getByRole("button", { name: "小程序访客" })).toBeVisible();
  await expect(clients.getByRole("button", { name: "小程序" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await clients.getByRole("button", { name: "Web" }).click();
  await expect(page).toHaveURL("/identity/users");
  profile.menus = profile.menus.filter(
    // 管理动作仍在，但已无小程序入口菜单。
    (menu) => menu.route !== "/identity/mini-users",
  );
  await page.reload();
  await expect(page.getByRole("button", { name: testUser.displayName })).toBeVisible();
  await expect(clients).toHaveCount(0);
});

// 更换每页条数时回到第一页，重载后按同一页大小恢复原始位置。
test("分页只使用所选页大小，重载后不偏移", async ({ page }) => {
  await workspaceGateway(page);
  await page.goto("/identity/users");
  const size = page.getByRole("combobox", { name: "每页条数" });
  const table = page.getByRole("table", { name: "Web 用户" });
  const next = page.getByRole("button", { name: "下一页" });
  await expect(size).toHaveValue("20");
  await next.click();
  await expect(table.getByRole("button", { name: "成员21", exact: true })).toBeVisible();
  await size.selectOption("10");
  await expect(table.getByRole("button", { name: "成员1", exact: true })).toBeVisible();
  await expect(table.getByRole("button")).toHaveCount(10);
  await next.click();
  const target = table.getByRole("button", { name: "成员11", exact: true });
  await expect(target).toBeVisible();
  await page.reload();
  await expect(target).toBeVisible();
  await expect(size).toHaveValue("10");
  await size.selectOption("50");
  await expect(table.getByRole("button")).toHaveCount(50);
  await expect(table.getByRole("button", { name: "成员1", exact: true })).toBeVisible();
});
