import { expect, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 搜索子组时仍能确认直属上级，成员数量不包含下级组。
test("搜索用户组后保留上级、组编码及直属人数", async ({ page }) => {
  await identityGateway(page, ["group.read"]);
  await page.route(
    "/api/v1/identity/groups?client=web",
    // 使用同一个父子组样本验证树形行和搜索后的分支定位。
    (route) =>
      route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: {
            items: [
              {
                id: "0",
                parentId: "",
                client: "web",
                name: "运维中心",
                code: "ops",
                memberCount: 3,
                enabled: true,
              },
              {
                id: "2",
                parentId: "0",
                client: "web",
                name: "巡检组",
                code: "check",
                memberCount: 8,
                enabled: true,
              },
            ],
          },
        },
      }),
  );
  await page.goto("/identity/groups");
  const row = page.getByRole("row", { name: /巡检组/ });
  await expect(row).toContainText("check");
  await page.getByPlaceholder("搜索组名或编码").fill("check");
  await expect(page.getByRole("row", { name: /ops/ })).toHaveCount(0);
  await expect(row).toContainText("运维中心");
  await expect(row).toContainText("8 人");
  await expect(page.getByRole("heading", { name: "用户组", level: 1 })).toHaveCount(1);
});

// 角色行避免并排展示大量操作，授权和更多菜单均只列出可用动作。
test("窄屏深色下按键盘进入角色授权与状态菜单", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await identityGateway(page, ["role.read", "menu.read", "field_scope.read", "role.status"], true);
  await page.goto("/identity/roles");
  const row = page.getByRole("row", { name: /区域巡检/ });
  await row.getByRole("button", { name: "授权" }).press("Enter");
  await expect(page.getByRole("menuitem", { name: "菜单", exact: true })).toBeVisible();
  await expect(row.getByText("区域巡检")).toBeInViewport({ ratio: 0.95 });
  await expect(page.getByRole("menuitem", { name: "字段", exact: true })).toBeVisible();
  await expect(page.getByRole("menuitem", { name: /设备范围|动作/ })).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(row.getByRole("button", { name: "授权" })).toBeFocused();
  await row.getByRole("button", { name: /更多/ }).press("Enter");
  await expect(page.getByRole("menuitem", { name: /编辑|删除/ })).toHaveCount(0);
  await page.getByRole("menuitem", { name: "停用" }).click();
  await expect(page.getByRole("dialog", { name: "停用角色" })).toBeVisible();
});
