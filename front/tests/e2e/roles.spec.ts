import { expect, type Page, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 角色相关业务在浏览器边界完整拦截，登录和权限复核沿用同一个模拟网关。
async function rolesGateway(page: Page, permissions: string[]) {
  const activePermissions = [...permissions];
  await identityGateway(page, activePermissions);
  const writes: unknown[] = [];
  const roles = Array.from(
    { length: 14 },
    // 首个角色已停用但仍有直接绑定，其余角色可供分配。
    (_, index) => ({
      id: String(index),
      client: "web",
      name: `质检岗位${index}`,
      code: `qa_${index}`,
      enabled: index !== 0,
      deviceScope: "none",
    }),
  );
  await page.route(
    "/api/v1/identity/**",
    // 未声明的操作直接中断，测试不向真实网关发出请求。
    async (route) => {
      const req = route.request();
      const url = new URL(req.url());
      const resource = url.pathname.slice("/api/v1/identity/".length);
      if (req.headers().authorization !== "Bearer mock-qa") return route.abort();
      let data: object;
      if (req.method() === "GET" && url.searchParams.get("client") === "web") {
        if (resource === "roles") data = { items: roles, total: roles.length };
        else if (resource === "groups")
          data = {
            items: [
              {
                id: "-4",
                parentId: "",
                client: "web",
                name: "质检组",
                code: "qa",
                enabled: true,
                memberCount: 1,
              },
            ],
          };
        else if (resource === "groups/-4/roles")
          data = { items: [{ role: roles[0], direct: true, groups: [] }] };
        else return route.abort();
      } else if (req.method() === "PUT" && resource === "groups/-4/roles") {
        writes.push(req.postDataJSON());
        data = { id: "-4" };
      } else if (req.method() === "POST" && resource === "roles") {
        const body: { name: string; code: string; enabled: boolean } = req.postDataJSON();
        writes.push(body);
        // 模拟复核时同一个管理员的权限已更新，成功提示应保留。
        activePermissions.push("role.assign");
        roles.unshift({ ...body, id: "-9", client: "web", deviceScope: "none" });
        data = { id: "-9" };
      } else return route.abort();
      return route.fulfill({
        json: { code: 0, message: "OK", traceId: "0123456789abcdef0123456789abcdef", data },
      });
    },
  );
  return writes;
}

// 验证创建后重新取数和筛选，并确认独立动作权限不能解锁其他按钮。
test("创建停用角色后按编码筛选，不展示未经授权的动作", async ({ page }) => {
  const writes = await rolesGateway(page, ["role.read", "role.create"]);
  await page.goto("/identity/roles");
  await expect(page.getByText("质检岗位0", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "角色管理", level: 1 })).toHaveCount(1);
  await page.getByRole("button", { name: "新建角色" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("角色名称").fill("试验岗位");
  await dialog.getByLabel("角色编码").fill("pilot");
  await dialog.getByRole("button", { name: "创建角色" }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText("已创建「试验岗位」")).toBeVisible();
  await page.getByPlaceholder("搜索角色名称或编码").fill("PILOT");
  await page.getByLabel("角色状态").selectOption("disabled");
  await expect(page.getByRole("row", { name: /试验岗位/ })).toBeVisible();
  await expect(page.getByText("已创建「试验岗位」")).toBeVisible();
  await expect(
    page.getByRole("button", { name: /^(编辑|删除|小程序|停用|启用|菜单|动作|字段|设备范围)$/ }),
  ).toHaveCount(0);
  expect(writes).toEqual([{ client: "web", name: "试验岗位", code: "pilot", enabled: false }]);
});

// 窄屏上跨页勾选，并在过滤后提交所有直接角色。
test("用户组角色保留停用项和其他页的选择", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  const writes = await rolesGateway(page, ["group.read", "role.read", "role.assign"]);
  await page.goto("/identity/groups");
  await page.getByRole("button", { name: "角色", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByRole("checkbox", { name: /质检岗位0/ })).toBeChecked();
  await dialog.getByRole("checkbox", { name: /质检岗位2/ }).check();
  await dialog.getByRole("button", { name: "下一页" }).click();
  await dialog.getByRole("checkbox", { name: /质检岗位13/ }).check();
  await dialog.getByPlaceholder("搜索角色名称或编码").fill("qa_13");
  // 筛选仅改变候选列表，保存前仍能核对新增项的实际范围。
  await expect(dialog.getByRole("status").filter({ hasText: "新增" })).toContainText("质检岗位2");
  const refresh = page.waitForResponse("**/api/v1/account/me", { timeout: 5000 });
  await dialog.getByRole("button", { name: "保存分配" }).click();
  await refresh;
  await expect(dialog).toHaveCount(0);
  expect(writes).toEqual([{ client: "web", roleIds: ["0", "2", "13"] }]);
});
