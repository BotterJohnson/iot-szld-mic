import { expect, type Page, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 记录关闭标签时的确认并拒绝放弃，便于继续检查回填状态。
function keepDraft(page: Page) {
  const prompts: string[] = [];
  page.on(
    "dialog",
    // 原生确认中无需向测试日志复制用户输入。
    async (dialog) => {
      prompts.push(dialog.type());
      await dialog.dismiss();
    },
  );
  return prompts;
}

// 资源段是受控输入，连续修改后清空应准确回到初始状态。
test("菜单与动作各自绑定提交按钮，清空动作编码后不再提醒", async ({ page }) => {
  const gateway = await identityGateway(page, [
    "menu.read",
    "menu.create",
    "permission.read",
    "permission.create",
  ]);
  const prompts = keepDraft(page);
  await page.goto("/identity/menus");
  await page.getByRole("button", { name: "新建菜单" }).click();
  const editor = page.getByRole("dialog");
  const menuId = await editor.locator("form").getAttribute("id");
  await page.getByRole("link", { name: "权限管理" }).click();
  await page.getByRole("button", { name: "新建动作" }).click();
  const actionId = await editor.locator("form").getAttribute("id");
  expect(actionId).not.toBe(menuId);
  await expect(editor.getByRole("button", { name: "创建", exact: true })).toHaveAttribute(
    "form",
    actionId ?? "",
  );
  const resource = editor.getByLabel("资源", { exact: true });
  await resource.fill("sensor");
  await resource.fill("device");
  const close = page.getByRole("button", { name: "关闭权限管理", exact: true });
  await close.click();
  expect(prompts).toEqual(["confirm"]);
  await resource.clear();
  await close.click();
  await expect(page.getByRole("tab", { name: "权限管理" })).toHaveCount(0);
  expect(prompts).toEqual(["confirm"]);
  expect(gateway.writes).toEqual([]);
});

// 搜索和只读查看不算编辑，直接分配发生变化时才阻止关闭。
test("用户组角色勾选与撤销准确控制标签关闭提示", async ({ page }) => {
  const gateway = await identityGateway(page, ["role.read", "group.read", "role.assign"], true);
  const prompts = keepDraft(page);
  let reads = 0;
  await page.route(
    "/api/v1/identity/groups/18/roles**",
    // 只补充统一隔离网关缺少的组直授，记录切回标签时是否覆盖快照。
    async (route) => {
      const req = route.request();
      if (req.method() !== "GET") return route.fallback();
      reads++;
      return route.fulfill({
        json: {
          code: 0,
          message: "OK",
          data: { items: [] },
          traceId: "0123456789abcdef0123456789abcdef",
        },
      });
    },
  );
  await page.goto("/identity/roles");
  await page.getByRole("link", { name: "用户组", exact: true }).click();
  await page.getByRole("button", { name: "角色", exact: true }).click();
  const panel = page.getByRole("dialog");
  await panel.getByRole("searchbox").fill("巡检");
  const role = panel.getByRole("checkbox", { name: /区域巡检/ });
  await role.check();
  const initialReads = reads;
  await page.getByRole("tab", { name: "角色管理" }).click();
  await page.getByRole("tab", { name: "用户组" }).click();
  await expect(role).toBeChecked();
  expect(reads).toBe(initialReads);
  const close = page.getByRole("button", { name: "关闭用户组", exact: true });
  await close.click();
  expect(prompts).toEqual(["confirm"]);
  await expect(role).toBeChecked();
  await role.uncheck();
  await close.click();
  await expect(panel).toHaveCount(0);
  expect(prompts).toEqual(["confirm"]);
  expect(gateway.writes).toEqual([]);
});
