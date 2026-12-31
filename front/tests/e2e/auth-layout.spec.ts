import { expect, test } from "@playwright/test";
import { mockGateway } from "./gateway";

// 核对登录与注册的品牌连续性，窄屏下主题开关和操作入口也应留在视口内。
test("切换认证页面保留品牌和窄屏操作入口", async ({ page }) => {
  await mockGateway(page);
  await page.setViewportSize({ width: 360, height: 740 });
  await page.emulateMedia({ reducedMotion: "reduce", colorScheme: "dark" });
  await page.goto("/login");
  const brand = page.getByText("DeviceCloud", { exact: true });
  await expect(brand).toBeInViewport();
  await page.getByRole("link", { name: "注册账号" }).click();
  await expect(brand).toBeInViewport();
  await expect(page.getByRole("button", { name: "切换主题" })).toBeInViewport();
  await expect(page.getByRole("button", { name: "提交注册" })).toBeInViewport();
  await expect(page.getByRole("link", { name: "返回登录" })).toBeInViewport();
});
