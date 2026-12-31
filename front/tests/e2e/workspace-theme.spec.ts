import { expect, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 主题切换不应重建正在操作的业务页；切回自动后立即跟随系统，手动选择在刷新后保留。
test("工作区显示当前外观模式并保留筛选现场", async ({ page }) => {
  await identityGateway(page, ["user.read"]);
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("/identity/users");
  const theme = page.getByRole("button", { name: "切换主题", exact: true });
  const root = page.locator("html");
  await expect(theme).toHaveText("跟随系统");
  await expect(root).toHaveCSS("color-scheme", "dark");
  const input = page.locator("main input").first();
  await input.fill("demo");
  await theme.click();
  await page.getByRole("menuitemradio", { name: "浅色" }).click();
  await expect(theme).toHaveText("浅色");
  await expect(root).toHaveCSS("color-scheme", "light");
  await expect(input).toHaveValue("demo");
  await page.reload();
  await expect(theme).toHaveText("浅色");
  await expect(root).toHaveCSS("color-scheme", "light");
  await theme.click();
  await page.getByRole("menuitemradio", { name: "跟随系统" }).click();
  await expect(theme).toHaveText("跟随系统");
  await expect(root).toHaveCSS("color-scheme", "dark");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(root).toHaveCSS("color-scheme", "light");
});

// 首帧只按访客偏好或系统上色，不能在会话确认前借用上一个账号的设置。
test("主应用加载前应用访客外观", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await page.addInitScript(
    // 模拟访客明确选了深色，同时保留另一账号的相反选择。
    () => {
      localStorage.setItem("ui.theme.guest", "dark");
      localStorage.setItem("ui.theme.1", "light");
    },
  );
  await page.route(
    "**/src/main.tsx*",
    // 暂停应用入口，单独验证首帧初始化，禁止触达业务接口。
    (route) => route.fulfill({ contentType: "text/javascript", body: "" }),
  );
  await page.goto("/login");
  await expect(page.locator("html")).toHaveCSS("color-scheme", /dark/);
});

// 激活的标签从顶栏中抬起并衔接正文，非活动页保留标题和可用的关闭入口。
test("切换页签时只有当前页与正文同色", async ({ page }) => {
  await identityGateway(page, ["user.read", "group.read"]);
  await page.goto("/identity/users");
  const users = page.getByRole("tab", { name: "用户管理", exact: true });
  await page.getByRole("link", { name: "用户组", exact: true }).click();
  const groups = page.getByRole("tab", { name: "用户组", exact: true });
  await expect(groups).toHaveAttribute("aria-selected", "true");
  const background = await page.locator("html").evaluate(
    // 读取实际主题背景，避免断言固定色值。
    (el) => getComputedStyle(el).backgroundColor,
  );
  await expect(groups).toHaveCSS("background-color", background);
  await users.click();
  await expect(users).toHaveAttribute("aria-selected", "true");
  await expect(users).toHaveCSS("background-color", background);
  await expect(groups).not.toHaveCSS("background-color", background);
});
