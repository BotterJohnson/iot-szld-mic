import { expect, type Page, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const asset = {
  id: "-8",
  name: "北区终端",
  deviceNo: "0007",
  sn: "01234",
  status: "enabled",
  modelId: "2",
};
// 只模拟本次用例的设备，所有指令都在浏览器内截断。
async function fleet(page: Page, permissions: string[]) {
  return businessGateway(
    page,
    { "/devices": "设备列表" },
    ["device.read", ...permissions],
    // 按标准网关响应提供脱敏档案、导入反馈和运行证据。
    (path, req) => {
      if (path === "fleet/search") return { total: 1, items: [asset] };
      if (path === "devices/-8") return asset;
      if (path === "fleet/devices/-8") return req.method() === "PUT" ? { id: "-8" } : asset;
      if (path === "fleet/devices/-8/model-preview")
        return {
          confirmation: "proof",
          items: [{ id: "1", name: "启动能力", code: "run_control", before: true, after: false }],
        };
      if (path === "fleet/import")
        return {
          rows: [
            { row: 1, id: "17" },
            { row: 2, error: "duplicate_device_no" },
          ],
        };
      if (path === "devices/-8/snapshot")
        return { reported: true, connectivity: "unknown", lastHeartbeatAtMs: 1730000000000 };
      if (path === "devices/-8/timeline")
        return {
          samples: [{ receivedAtMs: 1730000000000, gapMs: 61000 }],
          periods: [{ state: "unknown", fromMs: 1730000000000, toMs: 1730000061000 }],
        };
      if (path === "fleet/devices/-8/capabilities")
        return {
          items: [
            {
              id: "1",
              code: "run_control",
              name: "启动能力",
              enabled: true,
              modelDefault: true,
              effective: true,
            },
          ],
        };
      if (path === "devices/-8/commands/start")
        return {
          id: "23",
          requestId: req.postDataJSON().requestId,
          status: "queued",
          command: "start",
          createdAtMs: 1730000000000,
          reason: "outcome_unknown",
        };
      if (path === "devices/-8/commands") return { total: 0, items: [] };
    },
  );
}

// 改型号先展示实际变化，未改的其他字段不进入请求。
test("型号变更需确认能力差异", async ({ page }) => {
  const requests = await fleet(page, ["device.update"]);
  await page.goto("/devices");
  await page.getByText("北区终端", { exact: true }).first().click();
  await page.getByRole("button", { name: "档案与能力" }).click();
  await page.getByRole("button", { name: "编辑档案" }).click();
  await page.getByLabel("型号编号", { exact: true }).fill("7");
  await page.getByRole("button", { name: "预览变更" }).click();
  await expect(page.getByText("启动能力", { exact: true })).toBeVisible();
  expect(
    requests.some(
      // 预览只允许查询。
      (req) => req.method() === "PUT",
    ),
  ).toBe(false);
  await page.getByRole("button", { name: "确认保存" }).click();
  await expect
    .poll(
      // 只发送变更的型号和本次确认值。
      () =>
        requests
          .find(
            // 锁定唯一保存请求。
            (req) => req.method() === "PUT",
          )
          ?.postDataJSON(),
    )
    .toEqual({ fields: { modelId: "7" }, confirmation: "proof" });
});

// 导入预览不写入，成功和重复行都要可见。
test("分行预览导入并保留前导零", async ({ page }) => {
  const requests = await fleet(page, ["device.import"]);
  await page.goto("/devices");
  await page.getByRole("button", { name: "批量导入" }).click();
  await page.getByLabel("粘贴表格").fill("通信编号,名称,SN\n001,甲,0002\n001,乙,0003");
  await expect(page.getByText("0002", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "确认导入 2 行" }).click();
  await expect(page.getByText("通信编号重复")).toBeVisible();
  expect(
    requests
      .find(
        // 核对网关实际收到的独立文本标识。
        (req) => req.url().endsWith("/fleet/import"),
      )
      ?.postDataJSON().rows[0],
  ).toEqual({ deviceNo: "001", name: "甲", sn: "0002" });
});

// 未知区间不能冒充离线，启动须预先确认，结果未知时禁止自动重发。
test("运维时间线和命令回查", async ({ page }) => {
  const requests = await fleet(page, [
    "device_telemetry.read",
    "device_command.read",
    "device_command.send",
  ]);
  await page.goto("/devices");
  await page.getByText("北区终端", { exact: true }).first().click();
  await page.getByRole("button", { name: "运维时间线" }).click();
  await expect(page.getByText("1 分 1 秒", { exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "指令与应答" }).click();
  await page.getByRole("button", { name: "启动", exact: true }).click();
  await page.getByRole("button", { name: "确认启动" }).click();
  await expect(page.getByText(/结果未知/).first()).toBeVisible();
  await page.getByRole("button", { name: "回查应答" }).click();
  expect(
    requests.filter(
      // 回查与重发必须走不同的动作。
      (req) => req.url().includes("commands/start"),
    ),
  ).toHaveLength(1);
});

// 设备组和能力归属通过目录维护，变更型号默认值前核实受影响数量。
test("型号默认能力需使用刚刚获取的作用范围", async ({ page }) => {
  const requests = await businessGateway(
    page,
    { "/device-catalog": "产品目录" },
    ["device_catalog.read", "device_catalog.write"],
    // 目录测试中的型号具备一个尚未开启的推荐能力。
    (path, req) => {
      if (path === "device-catalog/products")
        return { total: 1, items: [{ id: "9", name: "测试产品", code: "P", enabled: true }] };
      if (path === "device-catalog/models")
        return {
          total: 1,
          items: [
            {
              id: "2",
              name: "甲型号",
              code: "M",
              enabled: true,
              productId: "9",
              productEnabled: true,
            },
          ],
        };
      if (path === "fleet/models/2/capability-preview")
        return { affected: 12, confirmation: "range" };
      if (path === "fleet/models/2/capabilities")
        return req.method() === "GET"
          ? {
              items: [
                {
                  id: "31",
                  code: "run_control",
                  name: "运行控制",
                  enabled: true,
                  modelDefault: false,
                  effective: false,
                },
              ],
            }
          : { id: "2" };
    },
  );
  await page.goto("/device-catalog");
  await page.getByRole("button", { name: "型号", exact: true }).click();
  await page.getByRole("button", { name: "默认能力" }).click();
  await page.getByRole("button", { name: "预览开启" }).click();
  await expect(page.getByText(/影响 12 台/)).toBeVisible();
  await page.getByRole("button", { name: "确认变更" }).click();
  await expect
    .poll(
      // 预览与确认必须使用同一组参数。
      () =>
        requests
          .find(
            // 只检查真正的更改。
            (req) => req.method() === "PUT",
          )
          ?.postDataJSON(),
    )
    .toEqual({ capabilityId: "31", enabled: true, confirmation: "range" });
});

// 手工报告故障与关闭的动作独立控制，不能因有报告权而显示维修入口。
test("只读故障单展示维修时间和内容", async ({ page }) => {
  await fleet(page, ["device_fault.read"]);
  await page.route(
    "**/api/v1/devices/-8/faults**",
    // 仅为目标单据提供记录，不允许写入。
    (route) => {
      const fault = {
        id: "21",
        description: "传感器无信号",
        status: "processing",
        createdAtMs: 1740000000000,
      };
      const data = route.request().url().endsWith("/21")
        ? {
            fault,
            fileIds: [],
            repairs: [{ id: "12", detail: "复核接线", createdAtMs: 1740000300000 }],
          }
        : { items: [fault], total: 1 };
      return route.fulfill({
        json: { code: 0, message: "ok", data, traceId: "0123456789abcdef0123456789abcdef" },
      });
    },
  );
  await page.goto("/devices");
  await page.getByText("北区终端", { exact: true }).first().click();
  await page.getByRole("button", { name: "故障与维修" }).click();
  await page.getByText("传感器无信号").click();
  await expect(page.getByText("复核接线")).toBeVisible();
  await expect(page.getByRole("button", { name: /登记维修|关闭故障|报告故障/ })).toHaveCount(0);
});

for (const result of ["未受理", "已发送", "有冲突"]) {
  // 接受请求与收到应答是不同阶段。客户端拒绝可修正，冲突和待应答必须先回查。
  test(`启动指令处理${result}且不自动重发`, async ({ page }) => {
    await fleet(page, ["device_command.read", "device_command.send"]);
    let posts = 0;
    await page.route(
      "**/api/v1/devices/-8/commands/start",
      // 三种结果完全隔离在本用例中。
      (route) => {
        posts += 1;
        const code = result === "已发送" ? 0 : result === "未受理" ? 400 : 409;
        const data = code
          ? null
          : {
              id: "23",
              requestId: route.request().postDataJSON().requestId,
              status: "sent",
              command: "start",
              createdAtMs: 1730000000000,
              sentAtMs: 1730000000123,
            };
        return route.fulfill({
          status: code || 200,
          json: { code, message: "模拟结果", traceId: "0123456789abcdef0123456789abcdef", data },
        });
      },
    );
    await page.goto("/devices");
    await page.getByText("北区终端", { exact: true }).first().click();
    await page.getByRole("button", { name: "指令与应答" }).click();
    const start = page.getByRole("button", { name: "启动", exact: true });
    await start.click();
    const confirm = page.getByRole("button", { name: "确认启动" });
    await confirm.click();
    if (result !== "已发送") {
      await expect(page.getByRole("alert").last()).toBeVisible();
      if (result === "有冲突") await expect.soft(confirm).toBeDisabled();
      await page.getByRole("button", { name: "取消", exact: true }).click();
    } else await expect(page.getByText("已发送", { exact: true })).toBeVisible();
    if (result === "未受理") {
      await expect(start).toBeEnabled();
      await expect(page.getByText(/结果未知/)).toHaveCount(0);
    } else {
      await expect(start).toBeDisabled();
      await page.getByRole("button", { name: "回查应答" }).click();
      await expect(start).toBeDisabled();
    }
    expect(posts).toBe(1);
  });
}

// 延迟首个文件的本地读取，验证后来粘贴的预览始终优先，退出前保护未提交内容。
test("导入文件迟到不覆盖新输入，关闭需要确认", async ({ page }) => {
  const requests = await fleet(page, ["device.import"]);
  await page.goto("/devices");
  await page.getByRole("button", { name: "批量导入" }).click();
  const file = page.getByLabel("导入文件");
  await file.evaluate(
    // 只修改测试合成的文件实例，使用本地事件控制返回顺序。
    (input) => {
      const slow = new File([""], "slow.csv", { type: "text/csv" });
      // 覆盖合成文件的读取函数，保留真实选择事件。
      slow.text = () =>
        new Promise<string>(
          // 明确释放后才返回旧预览，不依赖计时器。
          (resolve) =>
            input.addEventListener(
              "finish-read",
              // 返回一行可被解析的旧表格。
              () => resolve("通信编号,名称\n08,旧文件"),
              { once: true },
            ),
        );
      const transfer = new DataTransfer();
      transfer.items.add(slow);
      (input as HTMLInputElement).files = transfer.files;
      input.dispatchEvent(new Event("change", { bubbles: true }));
    },
  );
  const pasted = "通信编号,名称\n09,后粘贴";
  const sheet = page.getByLabel("粘贴表格");
  await sheet.fill(pasted);
  await file.evaluate(
    // 确保文件读取完成后再比较预览。
    (input) => input.dispatchEvent(new Event("finish-read")),
  );
  await expect.soft(sheet).toHaveValue(pasted);
  await expect.soft(page.getByText("后粘贴", { exact: true })).toBeVisible({ timeout: 1000 });
  await page.keyboard.press("Escape");
  await expect(page.getByText("放弃未导入的表格？")).toBeVisible();
  await page.getByRole("button", { name: "继续编辑" }).click();
  await expect(sheet).toHaveValue(pasted);
  await page.getByRole("button", { name: "取消", exact: true }).click();
  await page.getByRole("button", { name: "放弃修改" }).click();
  await expect(sheet).toHaveCount(0);
  expect(
    requests.filter(
      // 离开不隐式提交。
      (request) => request.url().endsWith("fleet/import"),
    ),
  ).toHaveLength(0);
});

// 避开严格模式挂载后同步撤销的读取，网关仅收到有效的首屏和详情请求。
test("设备首屏和详情只发出有效读取", async ({ page }) => {
  const requests = await fleet(page, ["device_telemetry.read"]);
  await page.goto("/devices");
  await page.getByText("北区终端", { exact: true }).first().click();
  await expect(page.getByRole("button", { name: "档案与能力" })).toBeVisible();
  await expect(page.getByText("正在读取设备快照…")).toHaveCount(0);
  const details = requests.filter(
    // 区分单机详情和心跳快照。
    (req) => req.url().endsWith("/devices/-8"),
  );
  const list = requests.filter(
    // 顶部各生命周期计数采用不同条件，不能与主列表混计。
    (req) => req.url().endsWith("/fleet/search") && !req.postDataJSON().status,
  );
  const snapshots = requests.filter(
    // 列表和打开后的详情分别应核对一次心跳。
    (req) => req.url().endsWith("/devices/-8/snapshot"),
  );
  expect.soft(list).toHaveLength(1);
  expect.soft(details).toHaveLength(1);
  expect.soft(snapshots).toHaveLength(2);
});

// 组合条件的列表总数不能当作全量，点击全部设备主动恢复无条件的授权范围。
test("组合条件取消全量高亮并保留跨页总数", async ({ page }) => {
  const requests = await businessGateway(
    page,
    { "/devices": "设备列表" },
    ["device.read"],
    // 摘要可跨页，带型号时仅返回单条。
    (path, req) =>
      path === "fleet/search"
        ? { items: [asset], total: req.postDataJSON().modelId ? 1 : 109 }
        : undefined,
  );
  await page.goto("/devices");
  const all = page.getByRole("button", { name: "全部设备", exact: true });
  await expect(all).toContainText("109");
  await page.getByRole("button", { name: "筛选", exact: true }).click();
  await page.getByLabel("型号编号").fill("2");
  await page.getByRole("button", { name: "应用筛选", exact: true }).click();
  await expect(page.getByRole("button", { name: /筛选.*已应用/ })).toBeVisible();
  await expect(all).toHaveAttribute("aria-pressed", "false");
  await expect(all).toContainText("109");
  await all.click();
  await expect(all).toHaveAttribute("aria-pressed", "true");
  expect(
    requests.some(
      // 使用服务端组合检索，避免本页过滤伪装成全量。
      (req) => req.url().endsWith("/fleet/search") && req.postDataJSON().modelId === "2",
    ),
  ).toBe(true);
});

// 初始产品目录同样要避开同步取消的请求。
test("产品目录只读取一次初始列表", async ({ page }) => {
  const requests = await businessGateway(
    page,
    { "/device-catalog": "产品目录" },
    ["device_catalog.read"],
    // 初始产品无需查询型号和硬件。
    (path) =>
      path === "device-catalog/products"
        ? { total: 1, items: [{ id: "8", name: "低功耗终端", code: "X2", enabled: true }] }
        : undefined,
  );
  await page.goto("/device-catalog");
  await expect(page.getByText("低功耗终端", { exact: true })).toBeVisible();
  expect(requests).toHaveLength(1);
});

// 服务端生成时若标识已变化，不能把新旧档案混在同一份二维码里供人下载。
test("二维码核对当前可见的标识类型和前导零", async ({ page }) => {
  await fleet(page, []);
  await page.route(
    "**/api/v1/fleet/devices/-8/qr?*",
    // 模拟 SN 已变化，通信编号仍和档案一致。
    (route) => {
      const sn = new URL(route.request().url()).searchParams.get("field") === "sn";
      const data = {
        payload: sn ? "fleet:v1:sn:01235" : "fleet:v1:device_no:0007",
        pngBase64:
          "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
      };
      return route.fulfill({
        json: { code: 0, message: "成功", traceId: "0123456789abcdef0123456789abcdef", data },
      });
    },
  );
  await page.goto("/devices");
  await page.getByText("北区终端", { exact: true }).first().click();
  await page.getByRole("button", { name: "档案与能力" }).click();
  await page.getByRole("button", { name: "查看二维码" }).click();
  await expect
    .soft(page.getByText("标识已变化，请重新打开档案核对。"))
    .toBeVisible({ timeout: 1500 });
  await expect
    .soft(page.getByRole("link", { name: "下载二维码" }))
    .toHaveCount(0, { timeout: 800 });
  await page.getByRole("button", { name: "通信编号", exact: true }).click();
  await expect(page.getByText("fleet:v1:device_no:0007")).toBeVisible();
  await expect(page.getByRole("link", { name: "下载二维码" })).toBeVisible();
});
