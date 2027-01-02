import { expect, type Page, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const menus = {
  "/account": "个人主页",
  "/identity/users": "用户管理",
  "/devices": "设备列表",
  "/device-catalog": "产品目录",
  "/device-location": "定位复核",
  "/location-policies": "定位策略",
  "/firmware": "固件库",
  "/ota": "升级任务",
  "/rhythm/versions": "律动编排",
  "/rhythm/library": "模式与处方",
  "/platform/dictionaries": "数据字典",
  "/platform/parameters": "系统参数",
  "/platform/files": "私有文件",
  "/platform/login-audit": "登录审计",
  "/platform/operations": "操作审计",
  "/platform/jobs": "定时任务",
  "/platform/job-logs": "任务日志",
  "/platform/retention": "日志保留",
  "/platform/notices": "公告管理",
  "/platform/inbox": "消息中心",
  "/platform/services": "服务监控",
};
const permissions = [
  "account.view",
  "user.read",
  "device.read",
  "device_catalog.read",
  "device_telemetry.read",
  "device_command.read",
  "device_fault.read",
  "location.read",
  "location_policy.read",
  "firmware.read",
  "ota.read",
  "rhythm.read",
  "rhythm_legacy.read",
  "platform_dict.read",
  "platform_config.read",
  "platform_file.read",
  "platform_login.read",
  "platform_operation.read",
  "platform_job.read",
  "platform_job_log.read",
  "platform_retention.manage",
  "platform_notice.read",
  "platform_inbox.read",
  "platform_monitor.read",
  "rhythm.write",
  "rhythm.publish",
  "platform_notice.write",
  "platform_notice.publish",
  "location.review",
  "ota.review",
  "platform_job.write",
];
const version = { id: "9", version: "2.08", name: "日常舒缓", status: "draft", isDefault: false };
const level = {
  id: "11",
  name: "柔和渐进",
  code: "gentle",
  sortOrder: 1,
  nameEn: "Gentle",
  staticRate: 6,
  segments: [30, 42, 56, 65, 53, 41, 32].map(
    // 使用离散的实际协议频率和不等长分段测试可视化。
    (rateTenths, i) => ({ position: i + 1, rateTenths, durationMinutes: [2, 3, 4, 2, 4, 3, 2][i] }),
  ),
  totalMinutes: 20,
  prescriptionNo: 11,
  payloadHex: "0B01071E022A0338044102350429032002",
};
const mode = {
  id: "6",
  name: "舒展模式",
  nameEn: "Stretch",
  code: "stretch",
  sortOrder: 1,
  icon: "",
  background: "",
  modelIds: ["85", "116"],
  capabilities: ["run_control", "dynamic_frequency"],
  levels: [level],
};
const category = {
  id: "13",
  code: "relax",
  name: "轻柔放松",
  nameEn: "Relax",
  revision: 3,
  frozen: false,
  icon: "",
  sortOrder: 1,
  modes: [mode],
};
const now = 1798588200000;
const device = {
  id: "113",
  name: "北区共享终端",
  status: "enabled",
  sn: "0081C",
  deviceNo: "00187",
};
const bulletin = {
  id: "8",
  title: "周末维护时段调整",
  content:
    "本周六的例行维护移至 03:00 至 04:00。\n\n维护期间设备数据可能延迟更新。恢复后请刷新设备列表，查看最新的连接记录。",
  audience: "web",
  status: "draft",
  readCount: 0,
};
const task = {
  id: "85",
  version: "2.04",
  status: "closed",
  total: 3,
  pendingReview: 1,
  createdAt: now / 1000,
};
const target = {
  id: "7",
  deviceId: "100",
  batchId: "6",
  batchStatus: "finished",
  sequenceNo: 1,
  status: "transferred",
  reason: "",
  progress: 100,
  transferredAt: now / 1000,
  confirmation: "pending",
};

// 视觉用例全部拦截，只有合成数据可作为本地截图样本。
async function workspace(page: Page) {
  await businessGateway(
    page,
    menus,
    permissions,
    // 每个业务页仅响应自己的查询，未列出的动作禁止访问真实网关。
    (path, _request, url) => {
      if (path === "rhythm/versions")
        return {
          total: 3,
          items: [
            version,
            {
              ...version,
              id: "8",
              name: "基础律动",
              version: "2.07",
              status: "published",
              isDefault: true,
            },
            { ...version, id: "7", name: "体验目录", version: "1.05", status: "disabled" },
          ],
        };
      if (path === "rhythm/versions/9")
        return {
          ...version,
          categories: [
            category,
            { ...category, id: "14", name: "活力律动", code: "active", revision: 1 },
            { ...category, id: "15", name: "夜间舒眠", code: "sleep", revision: 2, frozen: true },
          ],
        };
      if (path === "platform/services")
        return {
          queriedAtMs: now,
          items: ["gateway", "identity", "device", "rhythm", "platform", "integration"].map(
            // 不为缺失样本伪造采集时间。
            (service) => ({
              service,
              state: service === "integration" ? "unknown" : "up",
              sampledAtMs: service === "integration" ? undefined : now - 12000,
            }),
          ),
        };
      if (path === "platform/notices")
        return {
          items: [
            bulletin,
            {
              ...bulletin,
              id: "7",
              title: "新版本操作指引",
              audience: "all",
              status: "published",
              publishedAtMs: now,
              readCount: 31,
            },
          ],
          total: 2,
        };
      if (path === "fleet/search") return { total: 1, items: [device] };
      if (path === "devices/113") return device;
      if (path === "devices/113/snapshot")
        return { reported: true, connectivity: "online", lastHeartbeatAtMs: now };
      if (path === "devices/113/timeline") {
        const end = Number(url.searchParams.get("toMs") ?? now);
        const interval = (end - Number(url.searchParams.get("fromMs") ?? end - 86400000)) / 5;
        return {
          samples: [125, 94, 63, 32, 1].map(
            // 相邻心跳以真实毫秒表示。
            (gap) => ({ receivedAtMs: end - gap * 1000, gapMs: 31000 }),
          ),
          periods: ["online", "unknown", "online", "offline", "online"].map(
            // 为键盘选择提供五段不同的连接证据。
            (state, i) => ({
              state,
              fromMs: end - (5 - i) * interval,
              toMs: end - (4 - i) * interval,
            }),
          ),
        };
      }
      if (path === "device-location/latest")
        return {
          total: 4,
          items: [
            [114.06, 22.57],
            [114.09, 22.6],
            [114.13, 22.54],
            [114.16, 22.63],
          ].map(
            // 使用没有实际设备关联的合成位置。
            ([longitude, latitude], index) => ({
              deviceId: String(1230 + index),
              point: {
                id: String(index),
                longitude,
                latitude,
                accuracyM: 25,
                coordinateSystem: "WGS84",
                locatedAt: now / 1000,
                province: "示例省",
                city: "示例市",
                district: "测试片区",
                address: `测试位置 ${index + 1}`,
              },
            }),
          ),
        };
      if (path === "device-location/devices/1230/setting")
        return { deviceId: "1230", enabled: false, policyEnabled: false };
      if (path === "device-location/devices/1230/calendar")
        return {
          today: "2026-12-30",
          days: [{ date: "2026-12-30", success: 1, failed: 0, pending: 0, planned: 0 }],
        };
      if (path === "device-location/devices/1230/tasks") return { items: [], total: 0 };
      if (path === "ota/tasks") return { items: [task], total: 1 };
      if (path === "ota/tasks/85")
        return {
          ...task,
          items: [
            target,
            {
              ...target,
              id: "8",
              deviceId: "101",
              confirmation: "mismatch",
              reportedVersion: "2.01",
              reportedAt: now / 1000 + 40,
            },
            {
              ...target,
              id: "9",
              deviceId: "102",
              confirmation: "confirmed",
              reportedVersion: "2.04",
              reportedAt: now / 1000 + 60,
            },
          ],
        };
    },
  );
}

// 桌面和窄屏不应出现页面级横向滚动，局部表格与时间带可独立滚动。
async function checkLayout(page: Page, name: string) {
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(page.locator(".biz-loading")).toHaveCount(0);
  const clips = await page.evaluate(
    // 检查页面和顶层抽屉，不对有意横向滚动的表格施加约束。
    () =>
      [
        ...document.querySelectorAll(
          "html,main.content,.biz-page .id-panel,.id-drawer-body,.id-drawer-footer",
        ),
      ]
        .filter(
          // 排除后台保留的不可见面板。
          (element) => element.clientWidth && element.scrollWidth > element.clientWidth + 2,
        )
        .map(
          // 只记录尺寸，不读取页面业务正文。
          (element) => [element.className, element.clientWidth, element.scrollWidth],
        ),
  );
  expect.soft(clips, name).toEqual([]);
  if (process.env.M3_SHOTS === "1")
    await page.screenshot({ path: `../.local/m3-ui/${name}.png`, animations: "disabled" });
}

for (const width of [1440, 1024, 390, 320]) {
  // 按既有浏览器流程检查不同主题、窄屏和键盘操作。
  test(`业务分栏与抽屉适配 ${width}`, async ({ page }) => {
    test.setTimeout(60000);
    await page.setViewportSize({
      width,
      height: width === 320 ? 667 : width === 390 ? 844 : width === 1024 ? 768 : 940,
    });
    await page.emulateMedia({
      colorScheme: width === 1024 || width === 390 ? "dark" : "light",
      reducedMotion: "reduce",
    });
    await workspace(page);
    const suffix = `-${width}`;
    await page.goto("/platform/services");
    await expect(page.getByRole("button", { name: /接口网关.*正常/ })).toBeVisible();
    await checkLayout(page, `services${suffix}`);
    // 首次进入业务页时，个人主页和当前页都要完整可点，不能只露出标题尾字。
    const tabs = page.getByRole("tablist", { name: "已打开的页面" });
    await expect
      .soft(tabs.getByRole("tab", { name: "个人主页" }))
      .toBeInViewport({ ratio: 1, timeout: 950 });
    await expect
      .soft(tabs.getByRole("tab", { name: "服务监控" }))
      .toBeInViewport({ ratio: 1, timeout: 950 });
    if (width === 1440) {
      const nav = page.getByRole("navigation", { name: "主导航" });
      const bounds = await nav.evaluate(
        // 导航图案不可遮盖小字号菜单，且搜索框不应与滚动区重叠。
        (element) => ({
          opacity: Number(
            getComputedStyle(element.closest(".rail") as HTMLElement, "::before").opacity,
          ),
          searchBottom: element.querySelector("label")?.getBoundingClientRect().bottom,
          menuTop: element.querySelector(".nav-groups")?.getBoundingClientRect().top,
        }),
      );
      expect.soft(bounds.opacity).toBeLessThanOrEqual(0.15);
      expect.soft(bounds.menuTop ?? 0).toBeGreaterThanOrEqual(bounds.searchBottom ?? 1);
    }
    await page.goto("/rhythm/versions");
    const edit = page.getByRole("button", { name: "编辑档位" });
    await expect(edit).toBeVisible();
    await checkLayout(page, `catalog${suffix}`);
    if (width === 1440)
      await expect.soft(page.locator(".score").first()).toBeInViewport({ ratio: 1, timeout: 1200 });
    await edit.click();
    await expect
      .soft(page.getByRole("slider", { name: "调整频率" }))
      .toBeInViewport({ ratio: 1, timeout: 1400 });
    await expect
      .soft(page.getByRole("button", { name: "预检分段", exact: true }))
      .toBeInViewport({ ratio: 1, timeout: 1100 });
    const second = page.getByRole("button", { name: "选中段号 2", exact: true });
    await second.press("Enter");
    await expect(second).toHaveAttribute("aria-pressed", "true");
    await checkLayout(page, `studio${suffix}`);
    await expect
      .soft(page.getByText("第 2 段 · 2–5 分钟", { exact: true }))
      .toBeVisible({ timeout: 1300 });
    await page.getByRole("button", { name: /第 3 段 · 5.6 Hz/ }).click();
    await expect
      .soft(page.getByText("第 3 段 · 5–9 分钟", { exact: true }))
      .toBeVisible({ timeout: 1300 });
    await page.keyboard.press("Escape");
    await expect(second).toBeHidden();
    await page.goto("/device-location");
    await expect(page.getByText(/测试位置 1/).first()).toBeVisible();
    await checkLayout(page, `locations${suffix}`);
    const search = page.getByRole("searchbox", { name: "设备主键", exact: true });
    // 使用短字段名，最窄支持宽度也要留出清除输入按钮的空间。
    await expect(search).toBeVisible({ timeout: 1200 });
    const toolbar = page.locator(".biz-page .id-toolbar").filter({ has: search });
    const offset = await toolbar.evaluate(
      // 以两个控件的中线核对，允许触摸按钮和搜索输入的高度不同。
      (bar) => {
        const search = bar.querySelector("input")?.getBoundingClientRect();
        const refresh = bar.querySelector('button[aria-label="刷新"]')?.getBoundingClientRect();
        if (!search || !refresh) throw new Error("未找到定位查询或刷新按钮");
        return Math.abs(search.y + search.height / 2 - refresh.y - refresh.height / 2);
      },
    );
    expect.soft(offset, "定位查询与刷新应同行").toBeLessThanOrEqual(2);
    // 在同一行内刷新只复查已提交的条件，不应顺带提交未完成的输入。
    await search.fill("临时输入");
    await toolbar.getByRole("button", { name: "刷新", exact: true }).click();
    await expect(page.getByText(/请输入有效的设备主键/)).toHaveCount(0);
    await expect(search).toHaveValue("临时输入");
    await page.goto("/devices");
    await page.getByText(device.name, { exact: true }).first().click();
    await page.getByRole("button", { name: "运维时间线" }).click();
    await expect(page.getByText("连接时间轴")).toBeVisible();
    await checkLayout(page, `timeline${suffix}`);
    const axis = page.getByRole("group", { name: "连接区间" });
    const periods = axis.getByRole("button");
    await expect.soft(axis.locator('button[tabindex="0"]')).toHaveCount(1, { timeout: 850 });
    await periods.last().press("ArrowLeft");
    await expect.soft(periods.nth(3)).toBeFocused({ timeout: 850 });
    await expect.soft(page.getByText(/^离线 · /)).toBeVisible({ timeout: 850 });
    await periods.nth(3).press("Home");
    await expect.soft(periods.first()).toBeFocused({ timeout: 850 });
    await periods.first().press("End");
    await expect.soft(periods.last()).toBeFocused({ timeout: 850 });
    await page.goto("/ota");
    await page
      .getByRole("button", { name: /查看任务/ })
      .first()
      .click();
    await expect(page.getByText("版本已确认", { exact: true })).toBeVisible();
    await checkLayout(page, `ota${suffix}`);
    await page.goto("/platform/notices");
    await expect(page.getByRole("article").getByText(bulletin.title)).toBeVisible();
    await checkLayout(page, `notices${suffix}`);
  });
}
