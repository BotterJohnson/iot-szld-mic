import { expect, type Page, test } from "@playwright/test";

const firstDevice = {
  id: "-9007199254740995",
  name: "一号楼照明控制器",
  sn: "000121",
  deviceNo: "080101",
  status: "enabled",
};
const secondDevice = {
  id: "17",
  name: "二号楼照明控制器",
  sn: "000122",
  deviceNo: "080102",
  status: "disabled",
};
const devices = [firstDevice, secondDevice];

// 记录设备搜索 JSON 参数，核对分页和生命周期是否由网关处理。
interface DeviceSearchQuery {
  keyword?: string;
  status?: "enabled" | "disabled" | "inactive";
  page?: number;
  pageSize?: number;
}

// 用不同权限和设备档案覆盖正常及受限的设备流程。
interface GatewayOptions {
  write?: boolean;
  read?: boolean;
  telemetry?: boolean;
  fleet?: typeof devices;
}

// 浏览器仅访问本地替身，模拟授权菜单、设备档案和目录写入后的重新查询。
async function deviceGateway(
  page: Page,
  { write = false, read = true, telemetry = false, fleet = devices }: GatewayOptions = {},
) {
  const permissions = ["device_catalog.read"];
  if (read) permissions.push("device.read");
  if (write) permissions.push("device_catalog.write");
  if (telemetry) permissions.push("device_telemetry.read");
  const products = [{ id: "7", code: "L01", name: "照明系列", enabled: true }];
  const calls: string[] = [];
  const searches: DeviceSearchQuery[] = [];
  await page.route(
    "/api/**",
    // 未约定的请求直接中止，禁止测试写入真实目录。
    async (route) => {
      const req = route.request();
      const { pathname } = new URL(req.url());
      // 统一构造成功响应，便于验证网关响应解包。
      function ok(data: object) {
        return route.fulfill({
          json: { code: 0, message: "成功", data, traceId: "0123456789abcdef0123456789abcdef" },
        });
      }
      if (pathname === "/api/v1/auth/restore") {
        const now = Math.floor(Date.now() / 1000);
        return ok({
          accessToken: "mock-device",
          accessExpiresAt: now + 900,
          sessionExpiresAt: now + 3600,
          profile: {
            userId: "100",
            username: "qa",
            displayName: "测试管理员",
            roles: ["operator"],
            permissions,
            menus: ["devices", "device-catalog"].map(
              // 固定菜单，用独立权限验证直达门卫。
              (code, sortOrder) => ({
                code,
                title: sortOrder ? "产品目录" : "设备列表",
                kind: "page",
                parentCode: "",
                icon: "",
                sortOrder,
                route: `/${code}`,
              }),
            ),
          },
        });
      }
      calls.push(pathname);
      if (req.headers().authorization !== "Bearer mock-device") return route.abort();
      if (pathname === "/api/v1/fleet/search") {
        expect(req.method()).toBe("POST");
        const query: DeviceSearchQuery = req.postDataJSON();
        const { keyword = "", status, page = 1, pageSize = 12 } = query;
        searches.push(query);
        const matches = fleet.filter(
          // 仅返回符合生命周期和编号条件的设备档案，保留编号前导零。
          (item) =>
            (!status || item.status === status) &&
            (item.sn.includes(keyword) || item.deviceNo.includes(keyword)),
        );
        return ok({
          items: matches.slice((page - 1) * pageSize, page * pageSize),
          total: matches.length,
        });
      }
      for (const item of devices) {
        if (pathname === `/api/v1/devices/${item.id}`) {
          expect(req.method()).toBe("GET");
          if (item.id === "17") return ok({ ...item, lastHeartbeatAt: null });
          return ok({ ...item, lastHeartbeatAt: 1700000000, firmwareVersion: "001.02" });
        }
        if (pathname === `/api/v1/devices/${item.id}/snapshot`) {
          expect(req.method()).toBe("GET");
          if (!telemetry) return route.abort();
          return item.id === "17"
            ? ok({ reported: false, connectivity: "unknown" })
            : ok({
                reported: true,
                connectivity: "online",
                lastHeartbeatAtMs: 1700000060123,
                firmwareVersion: "001.03",
              });
        }
      }
      if (pathname === "/api/v1/device-catalog/products") {
        if (req.method() === "POST") {
          const data = req.postDataJSON();
          expect(data).toEqual({ code: "L02", name: "庭院系列", enabled: expect.any(Boolean) });
          products.push({ ...data, id: "8" });
          return ok({ id: "8" });
        }
        return ok({ items: products, total: products.length });
      }
      return route.abort();
    },
  );
  return { calls, searches };
}

// 保留列表筛选与选中目标，另一行缺少字段时不展示前一行的上报值。
test("设备查询、切换及返回", async ({ page }) => {
  await deviceGateway(page);
  await page.goto("/devices");
  const search = page.getByPlaceholder("按 SN 或通信编号搜索");
  await search.fill("000121");
  await search.press("Enter");
  await expect(page.getByText("二号楼照明控制器")).toHaveCount(0);
  await page.getByText("一号楼照明控制器", { exact: true }).first().click();
  await expect(page.getByText("001.02")).toBeVisible();
  await page.getByRole("button", { name: "返回列表" }).click();
  await expect(search).toHaveValue("000121");
  await search.fill("00012");
  await search.press("Enter");
  await page.getByText("二号楼照明控制器", { exact: true }).first().click();
  await expect(page.getByText("未上报")).toBeVisible();
  await expect(page.getByText("固件版本")).toHaveCount(0);
});

// 验证设备无读取权限时拦截直达，并保留独立目录的只读入口。
test("目录只读用户无法直达设备或写入产品", async ({ page }) => {
  const { calls } = await deviceGateway(page, { read: false });
  await page.goto("/devices");
  await expect(page.getByText("无权访问此页面")).toBeVisible();
  expect(calls).not.toContain("/api/v1/fleet/search");
  await page.goto("/device-catalog");
  await expect(page.getByText("照明系列")).toBeVisible();
  await expect(page.getByRole("button", { name: /新增|编辑|停用/ })).toHaveCount(0);
});

// 写入只在显式提交时发生，刷新后展示新产品。
test("新增产品后刷新目录", async ({ page }) => {
  await deviceGateway(page, { write: true });
  await page.goto("/device-catalog");
  await expect(page.getByText("照明系列")).toBeVisible({ timeout: 15000 });
  await page.getByRole("button", { name: "新增产品系列" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.locator('input[name="code"]').fill("L02");
  await dialog.locator('input[name="name"]').fill("庭院系列");
  await dialog.getByRole("button", { name: "创建", exact: true }).click();
  await expect(page.getByText("庭院系列", { exact: true })).toBeVisible();
});

// 深色窄屏由键盘打开侧滑面板，关闭后焦点回到原行。
test("窄屏键盘查看设备并返回", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await deviceGateway(page);
  await page.goto("/devices");
  const row = page.locator('button[data-device-id="-9007199254740995"]');
  await row.press("Enter");
  const detail = page.getByRole("dialog", { name: "设备详情" });
  await expect(detail.getByText("001.02")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(detail).toHaveCount(0);
  await expect(row).toBeFocused();
  await expect(row).toHaveAttribute("aria-pressed", "true");
});

// 暂停第一台详情，确认切到第二台时前一请求不再控制可见字段。
test("切换设备时丢弃迟到详情", async ({ page }) => {
  await deviceGateway(page);
  let finish!: () => void;
  const pending = new Promise<void>(
    // 在第二台设备显示后才放行首个详情。
    (resolve) => {
      finish = resolve;
    },
  );
  await page.route(
    "**/devices/-9007199254740995",
    // 将首个响应延迟到下一台设备已返回。
    async (route) => {
      await pending;
      await route.fallback();
    },
  );
  await page.goto("/devices");
  const started = page.waitForRequest("**/devices/-9007199254740995");
  await page.locator('button[data-device-id="-9007199254740995"]').click();
  await started;
  const detail = page.getByRole("dialog", { name: "设备详情" });
  await expect(detail).toBeVisible();
  await detail.getByRole("button", { name: "返回列表" }).press("ArrowRight");
  await expect(detail.getByText("未上报")).toBeVisible();
  finish();
  await expect(detail.getByText("二号楼照明控制器", { exact: true })).toBeVisible();
  await expect(detail.getByText("001.02")).toHaveCount(0);
});

// 第二页滚动到目标后打开详情，返回仍保留原页、筛选、选中行与滚动位置。
test("第二页查看详情后保持列表位置", async ({ page }) => {
  await page.setViewportSize({ width: 960, height: 640 });
  const fleet = Array.from(
    { length: 24 },
    // 第二页末尾放置可查询详情的固定编号设备。
    (_, i) =>
      i === 23
        ? secondDevice
        : {
            id: String(-100 + i),
            name: `测试设备 ${i}`,
            sn: `000${i}`,
            deviceNo: `080${i}`,
            status: "enabled",
          },
  );
  const { searches } = await deviceGateway(page, { fleet });
  await page.goto("/devices");
  const field = page.getByPlaceholder("按 SN 或通信编号搜索");
  await field.fill("000");
  await field.press("Enter");
  await page.getByRole("button", { name: "下一页" }).click();
  const row = page.locator('button[data-device-id="17"]');
  await row.scrollIntoViewIfNeeded();
  expect(searches).toContainEqual({ keyword: "000", page: 2, pageSize: 12 });
  const scroll = page.locator(".workspace-page-scroll").first();
  // 读取当前标签自身的滚动位置。
  const before = await scroll.evaluate((el) => el.scrollTop);
  expect(before).toBeGreaterThan(0);
  await row.click();
  await expect(page.getByText("未上报")).toBeVisible();
  await page.getByRole("button", { name: "返回列表" }).click();
  await expect(row).toHaveAttribute("aria-pressed", "true");
  await expect(field).toHaveValue("000");
  await expect(page.getByRole("button", { name: "第 2 页" })).toHaveAttribute(
    "aria-current",
    "page",
  );
  // 读取详情关闭后的列表位置。
  expect(
    await scroll.evaluate(
      // 读取当前标签自身的滚动位置。
      (el) => el.scrollTop,
    ),
  ).toBe(before);
});

// 运行快照供两种视图共用，在线快捷筛选只作用于已经加载的档案。
test("切换卡片和列表并在当前页筛选在线设备", async ({ page }) => {
  const { searches } = await deviceGateway(page, { telemetry: true });
  await page.goto("/devices");
  const first = page.locator('button[data-device-id="-9007199254740995"]');
  const second = page.locator('button[data-device-id="17"]');
  await expect(first).toBeVisible();
  await expect(second).toBeVisible();
  const tableView = page.getByRole("button", { name: "列表视图", exact: true });
  await tableView.click();
  await expect(tableView).toHaveAttribute("aria-pressed", "true");
  await expect(first).toBeVisible();
  await expect(second).toBeVisible();
  const cardView = page.getByRole("button", { name: "卡片视图", exact: true });
  await cardView.click();
  await expect(cardView).toHaveAttribute("aria-pressed", "true");

  // 未筛选时从主列表直接读取设备总数，只需另查两项生命周期计数。
  const all = page.getByRole("button", { name: "全部设备", exact: true });
  await expect(all).toContainText("2");
  await expect
    .poll(
      // 返回已拦截的搜索参数供异步断言。
      () => searches,
    )
    .toEqual(
      expect.arrayContaining([
        { page: 1, pageSize: 12 },
        { page: 1, pageSize: 1, status: "inactive" },
        { page: 1, pageSize: 1, status: "disabled" },
      ]),
    );
  expect(searches).toHaveLength(3);
  const searchesBefore = searches.length;
  await page.getByRole("button", { name: /^在线(?:\s|$)/ }).click();
  await expect(first).toBeVisible();
  await expect(second).toHaveCount(0);
  await expect(all).toContainText("2");
  expect(searches).toHaveLength(searchesBefore);

  await first.click();
  const detail = page.getByRole("dialog", { name: "设备详情" });
  await expect(detail.getByText("001.03", { exact: true })).toBeVisible();
});

// 生命周期快捷筛选须请求网关范围内的禁用设备。
test("禁用快捷筛选向网关查询全部禁用设备", async ({ page }) => {
  const fleet = [
    firstDevice,
    ...Array.from(
      { length: 11 },
      // 第一页只提供启用设备，禁用目标在第二页。
      (_, i) => ({
        id: String(-100 + i),
        name: `新增档案 ${i}`,
        sn: `000${i}`,
        deviceNo: `080${i}`,
        status: "enabled",
      }),
    ),
    secondDevice,
  ];
  const { searches } = await deviceGateway(page, { fleet });
  await page.goto("/devices");
  const first = page.locator('button[data-device-id="-9007199254740995"]');
  const second = page.locator('button[data-device-id="17"]');
  await expect(first).toBeVisible();
  await expect(second).toHaveCount(0);
  await page.getByRole("button", { name: /^已禁用(?:\s|$)/ }).click();
  await expect(first).toHaveCount(0);
  await expect(second).toBeVisible();
  expect(searches).toContainEqual({ page: 1, pageSize: 12, status: "disabled" });
});

// 档案读取权限独立于运行权限，浏览列表和详情均无需快照查询。
test("无运行读取权限时不请求快照", async ({ page }) => {
  const { calls } = await deviceGateway(page);
  await page.goto("/devices");
  await page.locator('button[data-device-id="-9007199254740995"]').click();
  const detail = page.getByRole("dialog", { name: "设备详情" });
  await expect(detail.getByText("一号楼照明控制器", { exact: true })).toBeVisible();
  await expect(detail.getByText("001.02", { exact: true })).toBeVisible();
  await detail.getByRole("button", { name: "返回列表" }).click();
  await expect(detail).toHaveCount(0);
  const snapshotCalls = calls.filter(
    // 检查所有设备快照路径，包括误发给其他设备的请求。
    (pathname) => pathname.endsWith("/snapshot"),
  );
  expect(snapshotCalls).toEqual([]);
});

// 旧开发网关对尚未注册的路径返回无业务码的 404，仍应可用 D01 搜索。
test("旧网关只显示基础查询并保留前导零", async ({ page }) => {
  const { calls } = await deviceGateway(page, { telemetry: true });
  await page.route(
    "**/api/v1/fleet/search",
    // 模拟路由尚未注册，区别于无权或业务错误。
    (route) => route.fulfill({ status: 404, body: "404 page not found" }),
  );
  await page.route(
    "**/api/v1/devices?*",
    // 老接口仍按授权列表过滤并分页。
    (route) => {
      const keyword = new URL(route.request().url()).searchParams.get("keyword");
      const items = keyword === "000121" ? [firstDevice] : devices;
      return route.fulfill({
        json: {
          code: 0,
          message: "成功",
          data: { items, total: items.length },
          traceId: "test-device",
        },
      });
    },
  );
  await page.goto("/devices");
  await expect(page.getByText(/当前网关仅支持基础查询/)).toBeVisible();
  await expect(page.getByLabel("生命周期")).toBeDisabled();
  const field = page.getByPlaceholder("按 SN 或通信编号搜索");
  await field.fill("000121");
  await field.press("Enter");
  await expect(page.locator("[data-device-id]")).toHaveCount(1);
  await expect(page.locator('[data-device-id="-9007199254740995"]')).toBeVisible();
  expect(calls.join(" ")).not.toContain("/snapshot");
});
