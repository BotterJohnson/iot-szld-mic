import { expect, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const job = {
  id: "0",
  code: "audit.hourly",
  name: "审计统计",
  handlerKey: "platform.audit_counts",
  cronExpr: "0 * * * *",
  timezone: "Asia/Shanghai",
  timeoutSeconds: 300,
  maxRetries: 0,
  retryDelaySeconds: 60,
  overlapPolicy: "skip",
  enabled: true,
};
const handlers = ["platform.audit_counts", "platform.purge_expired"];
const runKey = `manual:${"1".repeat(64)}`;
const log = {
  id: "7",
  jobId: "0",
  runKey,
  attempt: 1,
  triggerType: "manual",
  status: "queued",
  scheduledAt: 1700000000,
  summary: "",
};

// 普通任务写权限不包含日志清理，启用任务不能直接改定义。
test("任务编辑按处理器授权，新增不提交启用字段", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/platform/jobs": "定时任务" },
    ["platform_job.read", "platform_job.write"],
    // 模拟返回完整注册表，确保前端额外检查保留授权。
    (path, req) =>
      path === "platform/jobs"
        ? req.method() === "POST"
          ? { id: "45" }
          : { items: [job], total: 1, handlers }
        : undefined,
  );
  await page.goto("/platform/jobs");
  await expect(page.getByText("审计统计", { exact: true }).first()).toBeVisible();
  await expect(page.getByRole("button", { name: "编辑任务" })).toHaveCount(0);
  await page.getByRole("button", { name: "新增任务" }).click();
  await expect(page.locator('option[value="platform.purge_expired"]')).toHaveCount(0);
  await page.getByLabel("任务名称").fill("工作日统计");
  await page.getByLabel("任务编码", { exact: true }).fill("daily.audit");
  await page.getByLabel("Cron 表达式", { exact: true }).fill("*/0 * * * *");
  await expect(page.getByRole("button", { name: "保存", exact: true })).toBeDisabled();
  await page.getByLabel("Cron 表达式", { exact: true }).fill("0 8 * * 1-5");
  await page.getByRole("button", { name: "保存", exact: true }).click();
  await expect
    .poll(
      // 核验新增契约采用安全的默认停用状态。
      () =>
        calls
          .find(
            // 表单仅提交一次。
            (r) => r.method() === "POST",
          )
          ?.postDataJSON(),
    )
    .toEqual({
      name: "工作日统计",
      code: "daily.audit",
      handlerKey: "platform.audit_counts",
      cronExpr: "0 8 * * 1-5",
      timezone: "Asia/Shanghai",
      timeoutSeconds: 300,
      maxRetries: 0,
      retryDelaySeconds: 60,
      overlapPolicy: "skip",
    });
});

// 已登记不等于执行成功，返回运行标识可直接回查日志。
test("任务手动触发后按同一批次查看所有尝试", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/platform/jobs": "定时任务", "/platform/job-logs": "任务日志" },
    ["platform_job.read", "platform_job.run", "platform_job_log.read"],
    // 只给出排队证据。
    (path) => {
      if (path === "platform/jobs") return { items: [job], total: 1, handlers };
      if (path === "platform/jobs/0/trigger")
        return { id: "7", runKey, status: "queued", created: true };
      if (path === "platform/job-logs") return { total: 1, items: [log] };
    },
  );
  await page.goto("/platform/jobs");
  await page.getByRole("button", { name: "立即触发" }).click();
  await page.getByRole("button", { name: "确认触发" }).click();
  await expect(page.getByText(/已登记.*排队中/)).toBeVisible();
  await page.getByRole("button", { name: "查看本次日志" }).click();
  await expect(page.getByText(/第 1 次尝试/)).toBeVisible();
  const query = new URL(calls.at(-1)?.url() ?? "http://localhost").searchParams;
  expect(query.get("jobId")).toBe("0");
  expect(query.get("runKey")).toBe(runKey);
});

// 修改天数与类别后强制重新获取预览，设置与清理是两个互斥动作。
test("日志保留必须先预览、核对批次并确认", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/platform/retention": "日志保留" },
    ["platform_retention.manage"],
    // 只运行本地拦截的模拟批次，绝不访问日志存储。
    (path) => {
      if (path.endsWith("preview")) return { unset: 231, wouldExpire: 10, expired: 43 };
      if (path.endsWith("apply") || path.endsWith("purge")) return { affected: 15 };
    },
  );
  await page.goto("/platform/retention");
  await page.getByLabel("日志类别").selectOption("job");
  await page.getByLabel("保留天数", { exact: true }).fill("45");
  await page.getByLabel("批次上限", { exact: true }).fill("15");
  await page.getByRole("button", { name: "预览影响" }).click();
  await expect(page.getByText("231", { exact: true })).toBeVisible();
  await page.getByLabel("保留天数", { exact: true }).fill("30");
  await expect(page.getByRole("button", { name: "设置期限" })).toHaveCount(0);
  await page.getByRole("button", { name: "预览影响" }).click();
  await page.getByRole("button", { name: "设置期限" }).click();
  await expect(page.getByRole("button", { name: "确认设置" })).toBeDisabled();
  await page.getByRole("checkbox").check();
  await page.getByRole("button", { name: "确认设置" }).click();
  await expect(page.getByText(/实际处理 15 条/)).toBeVisible();
  const writes = calls.filter(
    // 仅允许预览对应的期限设置，禁止连带清理。
    (r) => r.method() === "POST",
  );
  expect(writes).toHaveLength(1);
  expect(writes[0]?.postDataJSON()).toEqual({ kind: "job", days: 30, limit: 15, confirmed: true });
});
