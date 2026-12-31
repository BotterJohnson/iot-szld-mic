import { expect, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 过滤后仍能区分同名菜单，编辑时保留完整的上级目录和页面归属。
test("菜单保留服务端顺序，状态筛选显示上级路径，切换权限页后恢复筛选", async ({ page }) => {
  await identityGateway(page, ["menu.read", "menu.update", "permission.read"]);
  const directory = {
    id: "1",
    client: "web",
    kind: "directory",
    title: "运维",
    code: "ops",
    route: "",
    icon: "",
    sortOrder: 0,
    enabled: true,
  };
  const child = {
    ...directory,
    id: "2",
    parentId: "1",
    kind: "page",
    title: "记录",
    route: "/logs",
    code: "ops.logs",
    enabled: false,
  };
  await page.route(
    "/api/v1/identity/menus?client=web",
    // 后端先返回顶层，子级排在另一组之后。
    (route) =>
      route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: {
            items: [directory, { ...directory, id: "3", title: "审计", code: "audit" }, child],
          },
        },
      }),
  );
  await page.goto("/identity/menus");
  const main = page.getByRole("main");
  const table = main.getByRole("table");
  await expect(table.getByRole("columnheader", { name: "菜单编码" })).toBeVisible();
  await expect(table.getByRole("row").nth(2)).toContainText("ops.logs");
  await main.getByRole("combobox", { name: "菜单状态" }).selectOption("disabled");
  await expect(table.getByRole("row")).toHaveCount(2);
  await expect(table.getByText("运维 / 记录")).toBeVisible();
  await page.getByRole("link", { name: "权限管理", exact: true }).click();
  await expect(main.getByRole("heading", { name: "权限管理", level: 1 })).toBeVisible();
  await expect(main.getByRole("status").filter({ hasText: "暂无动作" })).toBeVisible();
  await expect(table).toHaveCount(0);
  await expect(main.getByRole("button", { name: /新建动作|编辑|启用|停用/ })).toHaveCount(0);
  await page.getByRole("tab", { name: "菜单管理", exact: true }).click();
  await expect(table.getByText("运维 / 记录")).toBeVisible();
  await table.getByRole("button", { name: "编辑", exact: true }).click();
  await expect(page.getByLabel("上级目录")).toHaveValue("1");
});
