import { expect, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

// 授权入口较多时，直达与快捷搜索切换都必须能看到高亮位置与过滤框。
test("长导航把当前页滚入可见区并保持搜索可用", async ({ page }) => {
  await page.setViewportSize({ width: 1240, height: 690 });
  await businessGateway(
    page,
    {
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
    },
    [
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
    ],
    // 仅响应测试访问的两个只读页面。
    (path) =>
      path === "platform/services"
        ? { queriedAtMs: 1700000000000, items: [] }
        : path === "platform/jobs"
          ? { total: 0, items: [], handlers: [] }
          : undefined,
  );
  await page.goto("/platform/services");
  const nav = page.getByRole("navigation", { name: "主导航" });
  const search = nav.getByRole("searchbox");
  await expect(nav.getByRole("link", { name: "服务监控" })).toBeInViewport({ ratio: 0.95 });
  await expect(search).toBeInViewport({ ratio: 0.95 });
  await page.keyboard.press("Control+k");
  await search.fill("定时任务");
  await search.press("Enter");
  await expect(page.getByRole("heading", { name: "定时任务" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "定时任务" })).toBeInViewport({ ratio: 0.95 });
  await expect(search).toBeInViewport({ ratio: 0.95 });
});
