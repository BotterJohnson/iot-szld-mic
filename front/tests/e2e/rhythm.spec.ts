import { expect, type Page, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const summary = { id: "5", version: "1.09", name: "晨间目录", status: "draft", isDefault: false };
const level = {
  id: "11",
  name: "舒展",
  nameEn: "",
  code: "soft",
  sortOrder: 0,
  staticRate: 8,
  segments: [
    { position: 1, rateTenths: 40, durationMinutes: 3 },
    { position: 2, rateTenths: 52, durationMinutes: 2 },
  ],
  totalMinutes: 5,
  prescriptionNo: 11,
  payloadHex: "0B010228033402",
};
const mode = {
  id: "9",
  name: "日间律动",
  nameEn: "",
  code: "day",
  icon: "",
  background: "",
  sortOrder: 1,
  modelIds: ["12"],
  capabilities: ["run_control"],
  levels: [level],
};
const category = {
  id: "7",
  name: "舒缓",
  nameEn: "",
  code: "A",
  revision: 1,
  frozen: false,
  icon: "",
  sortOrder: 1,
  modes: [mode],
};
// 编辑、预检和发布分别受不同权限约束。
async function studio(page: Page, frozen = false) {
  return businessGateway(
    page,
    { "/rhythm/versions": "律动编排" },
    ["rhythm.read", "rhythm.write", "rhythm.publish"],
    // 预检只返回模拟时长，保存输入由测试独立核对。
    (path, req) => {
      if (path === "rhythm/versions") return { items: [summary], total: 1 };
      if (path === "rhythm/versions/5")
        return { ...summary, categories: [{ ...category, frozen }] };
      if (path === "rhythm/level-preview")
        return {
          valid: true,
          issues: [],
          totalMinutes:
            req.postDataJSON().segments[0].durationMinutes +
            req.postDataJSON().segments[1].durationMinutes,
        };
      if (path === "rhythm/versions/5/modes/9/levels") return { id: "11", versionId: "5" };
      if (path === "rhythm/versions/5/modes/9/fit-preview")
        return { matched: false, modelMatched: false, missingCapabilities: ["run_control"] };
      if (path === "rhythm/selection")
        return {
          ...summary,
          isDefault: true,
          status: "published",
          categories: [{ ...category, frozen: true }],
        };
    },
  );
}
// 拖动或键入后立即更新总时长，必须以新的连续顺序做预检和写入。
test("频率时间轴编辑、换序、预检与保存", async ({ page }) => {
  const reqs = await studio(page);
  await page.goto("/rhythm/versions");
  await page.getByRole("button", { name: "编辑档位" }).click();
  await page.getByRole("button", { name: /第 2 段.*5.2 Hz/ }).click();
  await page.getByLabel("频率（Hz）", { exact: true }).fill("6.7");
  await page.getByLabel("时长（分钟）", { exact: true }).fill("7");
  await page.getByRole("button", { name: "前移" }).click();
  await expect(page.getByText("共 10 分钟", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "预检分段" }).click();
  await expect(page.getByText(/预检通过/)).toBeVisible();
  await page.getByRole("button", { name: "保存档位" }).click();
  await expect
    .poll(
      // 检查最终落入 PUT 的单位、段号和顺序。
      () =>
        reqs
          .find(
            // 忽略预检 POST 和刷新查询。
            (req) => req.method() === "PUT",
          )
          ?.postDataJSON(),
    )
    .toMatchObject({
      levelId: "11",
      staticRate: 8,
      segments: [
        { position: 1, rateTenths: 67, durationMinutes: 7 },
        { position: 2, rateTenths: 40, durationMinutes: 3 },
      ],
    });
});
// 冻结状态在客户端必须收回子项编辑，不影响单独模拟匹配。
test("冻结分类必须先修订，适配预览区分未知型号和缺失能力", async ({ page }) => {
  const reqs = await studio(page, true);
  await page.goto("/rhythm/versions");
  await expect(page.getByRole("button", { name: "创建修订" })).toBeVisible();
  await expect(page.getByRole("button", { name: "编辑档位" })).toHaveCount(0);
  await page.getByRole("button", { name: "适配预览" }).click();
  await page.getByRole("button", { name: "开始匹配" }).click();
  await expect(page.getByText("型号不匹配")).toBeVisible();
  await expect(page.getByText(/缺少能力.*run_control/)).toBeVisible();
  expect(
    reqs
      .find(
        // 未输入型号时请求体不得填零。
        (req) => req.url().endsWith("fit-preview"),
      )
      ?.postDataJSON(),
  ).toEqual({ capabilities: [] });
});
// 客户端版本保留前导零，选择结果取自服务器返回的冻结目录。
test("选版预览不触发发布", async ({ page }) => {
  const reqs = await studio(page);
  await page.goto("/rhythm/versions");
  await page.getByRole("button", { name: "选版预览" }).click();
  await page.getByLabel("客户端版本").fill("01.10");
  await page.getByRole("button", { name: "匹配版本" }).click();
  await expect(page.getByText("命中版本 1.09")).toBeVisible();
  expect(
    reqs.some(
      // 查询版本不做浮点转换。
      (req) => req.url().endsWith("selection?dataVersion=01.10"),
    ),
  ).toBe(true);
  expect(
    reqs.every(
      // 选版与发布完全分离。
      (req) => req.method() === "GET",
    ),
  ).toBe(true);
});
// 处方操作只传分类主键，原始零频率必须保留。
test("独立目录按处方分类筛选并新建处方", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/rhythm/library": "模式与处方" },
    ["rhythm_legacy.read", "rhythm_legacy.write"],
    // 提供一个零主键分类，验证不能用真假值过滤。
    (path, req) => {
      if (req.method() === "POST") return { id: "80" };
      if (path === "rhythm/prescription-groups")
        return {
          total: 1,
          items: [{ id: "0", name: "基础类别", code: "A", sortOrder: 0, enabled: true }],
        };
      if (path === "rhythm/prescriptions" || path === "rhythm/device-modes")
        return { items: [], total: 0 };
    },
  );
  await page.goto("/rhythm/library");
  await page.getByRole("button", { name: "二级处方" }).click();
  await page.getByRole("button", { name: "新增处方" }).click();
  await page.getByLabel("所属分类", { exact: true }).selectOption("0");
  await page.getByLabel("编码", { exact: true }).fill("RX003");
  await page.getByLabel("中文名", { exact: true }).fill("基础节律");
  await page.getByLabel("协议值", { exact: true }).fill("0");
  await page.getByLabel("原始频率", { exact: true }).fill("0");
  await page.getByLabel("时长（分钟）", { exact: true }).fill("12");
  await page.getByRole("button", { name: "保存", exact: true }).click();
  await expect
    .poll(
      // 二级处方必须使用专用写入接口。
      () =>
        calls
          .find(
            // 核验实际提交的数据，不检查组件内部状态。
            (req) => req.method() === "POST" && req.url().endsWith("/rhythm/prescriptions"),
          )
          ?.postDataJSON(),
    )
    .toMatchObject({ groupId: "0", rate: 0, protocolValue: 0, durationMinutes: 12 });
});
// 取得设备可用目录只允许查询，不意味着已经发送或执行。
test("查看设备律动不发指令，缺少分派权限隐藏发送按钮", async ({ page }) => {
  const device = { id: "1", name: "样机", status: "enabled" };
  const requests = await businessGateway(
    page,
    { "/devices": "设备列表" },
    ["device.read", "rhythm_device.read"],
    // 动态档位的静态频率不下发。
    (path) => {
      if (path === "fleet/search") return { total: 1, items: [device] };
      if (path === "devices/1") return device;
      if (path === "rhythm/devices/1/catalog")
        return {
          versionId: "5",
          version: "1.09",
          protocol: "09CA",
          categories: [
            { ...category, modes: [{ ...mode, levels: [{ ...level, staticRate: undefined }] }] },
          ],
        };
    },
  );
  await page.goto("/devices");
  await page.getByText("样机", { exact: true }).first().click();
  await page.getByRole("button", { name: "设备律动" }).click();
  await expect(page.getByText(/09CA/).first()).toBeVisible();
  await expect(page.getByText("舒展", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: /下发/ })).toHaveCount(0);
  expect(
    requests.some(
      // 不得自动将目录选择转为设备指令。
      (req) => req.url().endsWith("/dispatch"),
    ),
  ).toBe(false);
});

// 设备接收应答只作为通信证据，回查不能生成第二条同类指令。
test("律动按目录主键确认一次并以原请求号回查", async ({ page }) => {
  const device = { id: "1", name: "样机", status: "enabled" };
  const requests = await businessGateway(
    page,
    { "/devices": "设备列表" },
    ["device.read", "rhythm_device.read", "rhythm_device.send", "device_command.read"],
    // 整个派发与回查由拦截器闭合，不访问设备服务。
    (path, req, url) => {
      if (path === "fleet/search") return { total: 1, items: [device] };
      if (path === "devices/1") return device;
      if (path === "rhythm/devices/1/catalog")
        return {
          versionId: "5",
          version: "1.09",
          protocol: "09C6",
          categories: [
            {
              ...category,
              modes: [
                {
                  ...mode,
                  levels: [{ id: "11", name: "舒展", nameEn: "", staticRate: 8, totalMinutes: 5 }],
                },
              ],
            },
          ],
        };
      if (path.endsWith("dispatch"))
        return {
          id: "56",
          requestId: req.postDataJSON().requestId,
          status: "queued",
          protocol: "09C6",
        };
      if (path === "devices/1/commands")
        return {
          total: 1,
          items: [
            {
              id: "56",
              requestId: url.searchParams.get("requestId"),
              status: "ack",
              command: "rhythm",
              createdAtMs: 50,
              sentAtMs: 70,
              ackAtMs: 122,
            },
          ],
        };
    },
  );
  await page.goto("/devices");
  await page.getByText("样机", { exact: true }).first().click();
  await page.getByRole("button", { name: "设备律动" }).click();
  await page.getByRole("button", { name: "下发档位" }).click();
  await page.getByRole("button", { name: "确认下发", exact: true }).click();
  await expect(page.getByText(/已登记/)).toBeVisible();
  await page.getByRole("button", { name: "回查应答" }).click();
  await expect(page.getByText("已应答", { exact: true })).toBeVisible();
  const writes = requests.filter(
    // 校验提交一次，且无附带协议原文。
    (r) => r.method() === "POST" && !r.url().endsWith("/fleet/search"),
  );
  expect(writes).toHaveLength(1);
  const payload = writes[0]?.postDataJSON();
  expect(payload).toEqual({ versionId: "5", levelId: "11", requestId: expect.any(String) });
  expect(
    requests.some(
      // 搜索列表也使用 POST，回查结果按指令路径与原号核对。
      (r) => r.url().includes(`/devices/1/commands?requestId=${payload.requestId}`),
    ),
  ).toBe(true);
});

// 没有任何发布目录时应解释原因并保留网关追踪号，不能误报为页面不存在。
test("选版无发布数据时解释空态并可继续输入", async ({ page }) => {
  await studio(page);
  await page.route(
    "**/api/v1/rhythm/selection",
    // 返回与真实网关同形的业务 404。
    (route) =>
      route.fulfill({
        status: 404,
        json: { code: 404, message: "无目录", traceId: "b".repeat(32), data: {} },
      }),
  );
  await page.goto("/rhythm/versions");
  await page.getByRole("button", { name: "选版预览" }).click();
  await page.getByRole("button", { name: "匹配版本" }).click();
  await expect(page.getByText(/暂无已发布版本/)).toBeVisible();
  await expect(page.getByText(new RegExp("b".repeat(32)))).toBeVisible();
  await page.getByLabel("客户端版本").fill("01.10");
  await page.getByRole("button", { name: "匹配版本" }).click();
  await expect(page.getByText("命中版本 1.09")).toBeVisible();
});

for (const current of ["档位", "草稿"]) {
  // 复核后仍有编排页读取权，撤回写权限必须同时关闭先前的编辑抽屉。
  test(`编辑中的${current}撤权即关闭且不补发`, async ({ page }) => {
    const requests = await businessGateway(
      page,
      { "/rhythm/versions": "律动编排" },
      ["rhythm.read", "rhythm.write"],
      // 模拟单独回收写权限，当前版本和页面均保留。
      (path) => {
        if (path === "rhythm/versions") return { items: [summary], total: 1 };
        if (path === "rhythm/versions/5") return { ...summary, categories: [category] };
        if (path === "account/me")
          return {
            userId: "100",
            username: "operator",
            displayName: "测试管理员",
            roles: ["operator"],
            permissions: ["rhythm.read"],
            menus: [
              {
                route: "/rhythm/versions",
                title: "律动编排",
                sortOrder: 0,
                code: "page0",
                kind: "page",
                parentCode: "",
                icon: "",
              },
            ],
          };
      },
    );
    await page.route(
      "**/api/v1/rhythm/level-preview",
      // 只模拟原预检收到的拒绝，不能让它触及实际网关。
      (route) =>
        route.fulfill({
          status: 403,
          json: {
            code: 403,
            message: "权限已调整",
            traceId: "0123456789abcdef0123456789abcdef",
            data: null,
          },
        }),
    );
    await page.goto("/rhythm/versions");
    let writes = 0;
    if (current === "档位") {
      await page.getByRole("button", { name: "编辑档位" }).click();
      await page.getByLabel("频率（Hz）", { exact: true }).fill("5.6");
      await page.getByRole("button", { name: "预检分段" }).click();
    } else {
      await page.route(
        "**/api/v1/rhythm/versions",
        // 仅首次写入由网关拒绝，授权复核后只允许查询目录。
        (route) => {
          if (route.request().method() === "GET") return route.fallback();
          writes += 1;
          return route.fulfill({
            status: 403,
            json: {
              code: 403,
              message: "权限已调整",
              traceId: "0123456789abcdef0123456789abcdef",
              data: null,
            },
          });
        },
      );
      await page.getByRole("button", { name: "新建草稿" }).click();
      await page.getByLabel("版本号", { exact: true }).fill("8.55");
      await page.getByLabel("目录名称", { exact: true }).fill("新草稿");
      await page.getByRole("button", { name: "保存", exact: true }).click();
    }
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.getByRole("button", { name: "适配预览" })).toBeVisible();
    await expect(page.getByRole("button", { name: "编辑档位" })).toHaveCount(0);
    expect(
      requests.filter(
        // 写入之外的动作不得跟随权限刷新发出。
        (request) => request.method() !== "GET",
      ),
    ).toHaveLength(0);
    expect(writes).toBe(current === "草稿" ? 1 : 0);
  });
}

// 直接在谱面拖动和键盘调节都只修改本地档位，选段不作废已经通过的预检。
test("谱面可拖动调频并按方向键精调和定位", async ({ page }) => {
  const requests = await studio(page);
  await page.goto("/rhythm/versions");
  await page.getByRole("button", { name: "编辑档位" }).click();
  const graph = page.locator(".score-live .score-track > button");
  const first = graph.first();
  const second = graph.nth(1);
  const rate = page.getByLabel("频率（Hz）", { exact: true });
  const check = page.getByRole("button", { name: "预检分段", exact: true });
  const save = page.getByRole("button", { name: "保存档位" });
  await expect
    .soft(page.locator(".id-drawer-footer").getByRole("button", { name: "预检分段" }))
    .toBeVisible({ timeout: 900 });
  await check.click();
  await expect(save).toBeEnabled();
  await first.press("ArrowRight");
  await expect.soft(second).toBeFocused({ timeout: 700 });
  await expect(save).toBeEnabled();
  await second.press("ArrowUp");
  await expect.soft(rate).toHaveValue("5.3", { timeout: 700 });
  await expect.soft(save).toBeDisabled({ timeout: 700 });
  await second.press("ArrowDown");
  await expect.soft(rate).toHaveValue("5.2", { timeout: 700 });
  await first.scrollIntoViewIfNeeded();
  const bounds = await first.boundingBox();
  if (!bounds) throw new Error("第一段未渲染");
  const x = bounds.x + bounds.width / 2,
    y = bounds.y + bounds.height / 2;
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x, y - bounds.height / 4, { steps: 8 });
  await page.mouse.up();
  await expect.soft(rate).toHaveValue("6.0", { timeout: 700 });
  await expect.soft(first).toHaveAttribute("aria-pressed", "true", { timeout: 700 });
  await expect.soft(save).toBeDisabled({ timeout: 700 });
  expect(
    requests.filter(
      // 选段、拖动或微调都不得请求真实保存。
      (req) => req.method() !== "GET",
    ),
  ).toHaveLength(1);
});

// 小屏校验失败不能藏在滚动区域之外，问题入口应聚焦相应段的错误字段。
test("小屏预检错误直接定位到指定段和输入框", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 744 });
  await studio(page);
  await page.route(
    "**/api/v1/rhythm/level-preview",
    // 按服务端连续序号返回第二段频率超限。
    (route) =>
      route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: {
            valid: false,
            totalMinutes: 0,
            issues: [{ index: 2, field: "rateTenths", reason: "range_10_to_80" }],
          },
        },
      }),
  );
  await page.goto("/rhythm/versions");
  await page.getByRole("button", { name: "编辑档位" }).click();
  const first = page.getByRole("button", { name: "选中段号 1", exact: true });
  const second = page.getByRole("button", { name: "选中段号 2", exact: true });
  await first.press("End");
  await expect.soft(second).toBeFocused({ timeout: 850 });
  await second.click();
  const rate = page.getByLabel("频率（Hz）", { exact: true });
  await rate.fill("9.1");
  await second.press("Home");
  await expect.soft(first).toBeFocused({ timeout: 850 });
  await first.click();
  await page.getByRole("button", { name: "预检分段" }).click();
  const issue = page.getByRole("button", { name: /第 2 段.*频率范围/ });
  await expect(issue).toBeInViewport({ ratio: 1, timeout: 1400 });
  await issue.click();
  await expect(second).toHaveAttribute("aria-pressed", "true");
  await expect(rate).toBeFocused();
  await expect(rate).toHaveValue("9.1");
  await rate.fill("4.1");
  await expect(issue).toHaveCount(0);
  await expect(page.getByRole("button", { name: "保存档位" })).toBeDisabled();
});
