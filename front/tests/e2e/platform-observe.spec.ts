import { expect, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const base = {
  id: "1",
  userId: "0",
  requestId: "trace_001",
  result: "denied",
  client: "web",
  occurredAtMs: 1767225600000,
};

// 登录审计授权不自动包含本人登录来源网段的查看权。
test("登录审计来源按两项额外权限收敛", async ({ page }) => {
  await businessGateway(
    page,
    { "/platform/login-audit": "登录审计" },
    ["platform_login.read", "login_log.view"],
    // 模拟上游意外带回字段，页面仍需隐藏。
    (path) =>
      path === "platform/audit/logins"
        ? { total: 1, items: [{ ...base, sourceNetwork: "192.0.2.0/24" }] }
        : undefined,
  );
  await page.goto("/platform/login-audit");
  await expect(page.getByText("trace_001", { exact: true }).first()).toBeVisible();
  await expect(page.getByText(/192\.0\.2/)).toHaveCount(0);
  await expect(page.getByText("来源网段")).toHaveCount(0);
});

// 浏览器时区不等于业务时区时，查询仍必须按北京自然时间转换。
test("操作审计按北京时间、动作和零主键筛选", async ({ page }) => {
  const requests = await businessGateway(
    page,
    { "/platform/operations": "操作审计" },
    ["platform_operation.read"],
    // 结果仅由变更数量、动作、资源标识构成。
    (path) =>
      path === "platform/audit/operations"
        ? {
            total: 1,
            items: [
              {
                ...base,
                deviceId: "0",
                action: "device.update",
                resourceType: "device",
                resourceId: "0",
                summary: "变更字段 2 项",
              },
            ],
          }
        : undefined,
  );
  await page.goto("/platform/operations");
  await page.getByRole("button", { name: "更多条件" }).click();
  await page.getByLabel("设备编号", { exact: true }).fill("0");
  await page.getByLabel("动作编码").fill("device.update");
  await page.getByLabel("开始时间").fill("2026-01-01T08:00");
  await page.getByRole("button", { name: "查询", exact: true }).click();
  await expect
    .poll(
      // 取实际查询字符串核对起始毫秒数。
      () => new URL(requests.at(-1)?.url() ?? "http://localhost").searchParams.get("fromMs"),
    )
    .toBe("1767225600000");
  const params = new URL(requests.at(-1)?.url() ?? "http://localhost").searchParams;
  expect(params.get("action")).toBe("device.update");
  expect(params.get("deviceId")).toBe("0");
  await page
    .getByRole("button", { name: /trace_001/ })
    .first()
    .click();
  await expect(page.getByText("变更字段 2 项", { exact: true }).last()).toBeVisible();
});

// 缺样本与指标端口异常分开，服务节点可聚焦查看采集时间。
test("服务采集图区分未知、异常与正常，支持按节点查看", async ({ page }) => {
  const queriedAtMs = 1767225600000;
  const queries = await businessGateway(
    page,
    { "/platform/services": "服务监控" },
    ["platform_monitor.read"],
    // 混合六个实际目标的三种采集状态。
    (path) =>
      path === "platform/services"
        ? {
            queriedAtMs,
            items: ["gateway", "device", "identity", "rhythm", "platform", "integration"].map(
              // 未知节点不伪造样本时间。
              (service) => ({
                service,
                state: service === "rhythm" ? "unknown" : service === "device" ? "down" : "up",
                sampledAtMs: service === "rhythm" ? undefined : queriedAtMs - 12000,
              }),
            ),
          }
        : undefined,
  );
  await page.goto("/platform/services");
  await page.getByRole("button", { name: /律动服务.*未知/ }).click();
  await expect(page.getByText("暂无可靠样本")).toBeVisible();
  await page.getByRole("button", { name: /设备服务.*异常/ }).click();
  await expect(page.getByText("采样距查询 12 秒")).toBeVisible();
  await expect(page.getByText(/设备离线/)).toHaveCount(0);
  expect.soft(queries).toHaveLength(1);
  await expect(page.locator(".sv-history > span")).toHaveCount(30);
  await expect(page.locator(".sv-history [data-state]")).toHaveCount(1);
  await expect(page.locator(".sv-history [aria-hidden=true]")).toHaveCount(29);
});
