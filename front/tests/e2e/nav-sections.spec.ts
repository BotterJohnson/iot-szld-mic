import { expect, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 组开关只影响菜单，不能切换路由、丢失筛选或重发业务请求。
test("分组独立收放，同一会话重载后记住状态，搜索临时展开", async ({ page }) => {
  const { reads } = await identityGateway(page, ["user.read", "group.read", "mini.manage"]);
  await page.goto("/identity/groups");
  const field = page.getByRole("searchbox", { name: "搜索组名或编码" });
  await field.fill("保留筛选");
  await expect(page.getByText("没有匹配的用户组")).toBeVisible();
  const count = reads.length;
  const nav = page.getByRole("navigation", { name: "主导航" });
  const group = nav.getByRole("button", { name: "用户与权限", exact: true });
  const mini = nav.getByRole("button", { name: "小程序", exact: true });
  const link = nav.getByRole("link", { name: "用户组" });
  await expect(group).toHaveAttribute("aria-expanded", "true");
  await group.locator("svg").click();
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await expect(link).toHaveCount(0);
  await expect(mini).toHaveAttribute("aria-expanded", "true");
  await expect(field).toHaveValue("保留筛选");
  await expect(page).toHaveURL("/identity/groups");
  expect(reads).toHaveLength(count);
  await group.press("Space");
  await group.press("Enter");
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await page.keyboard.press("Control+k");
  const search = nav.getByRole("searchbox");
  await search.fill("用户组");
  await expect(link).toBeVisible();
  await expect(group).toHaveAttribute("aria-expanded", "true");
  await search.press("Escape");
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await page.reload();
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await expect(mini).toHaveAttribute("aria-expanded", "true");
  await page.getByRole("button", { name: "收起侧栏" }).click();
  await expect(link).toBeVisible();
  await page.getByRole("button", { name: "展开侧栏" }).click();
  await expect(group).toHaveAttribute("aria-expanded", "false");
});

// 窄屏使用同一份收放状态，搜索时第一次退出只清空关键词。
test("深色窄屏按标题折叠，减少动效，关闭后桌面接续状态", async ({ page }) => {
  await identityGateway(page, ["user.read", "group.read", "mini.manage"]);
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await page.setViewportSize({ width: 375, height: 812 });
  await page.goto("/identity/groups");
  const open = page.getByRole("button", { name: "打开导航" });
  await open.click();
  const drawer = page.getByRole("dialog", { name: "导航" });
  const group = drawer.getByRole("button", { name: "用户与权限" });
  await group.locator("span").click();
  await expect(group).toHaveAttribute("aria-expanded", "false");
  expect(
    await group.evaluate(
      // 顺着按钮的受控区域核对实际渲染高度和过渡时长。
      (button) => {
        const body = document.getElementById(button.getAttribute("aria-controls") ?? "");
        return body && [body.offsetHeight, getComputedStyle(body).transitionDuration];
      },
    ),
  ).toEqual([0, "0s"]);
  const search = drawer.getByRole("searchbox");
  await search.fill("用户组");
  await expect(drawer.getByRole("link", { name: "用户组" })).toBeVisible();
  await search.press("Escape");
  await expect(search).toHaveValue("");
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await search.press("Escape");
  await expect(open).toBeFocused();
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect(page.getByRole("button", { name: "用户与权限" })).toHaveAttribute(
    "aria-expanded",
    "false",
  );
});
