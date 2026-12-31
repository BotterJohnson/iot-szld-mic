import { expect, type Page, test } from "@playwright/test";
import { identityGateway } from "./identity-gateway";

// 按网关编码顺序返回单动作和双动作两组，便于检查分组与排版。
async function openPermissions(page: Page, grants: string[] = []) {
  await identityGateway(page, ["permission.read", ...grants]);
  const read = {
    client: "web",
    id: "11",
    resource: "user",
    action: "read",
    code: "user.read",
    name: "查看用户",
    enabled: true,
  };
  const items = [
    { ...read, id: "12", resource: "role", code: "role.read", name: "查看角色" },
    read,
    { ...read, id: "13", action: "update", code: "user.update", name: "编辑用户", enabled: false },
  ];
  await page.route(
    "/api/v1/identity/permissions?client=web",
    // 在浏览器内返回完整动作字典。
    (route) =>
      route.fulfill({
        json: {
          code: 0,
          message: "成功",
          traceId: "0123456789abcdef0123456789abcdef",
          data: { items },
        },
      }),
  );
  await page.goto("/identity/permissions");
  const main = page.getByRole("main");
  await expect(main.getByText("user.update", { exact: true })).toBeVisible();
  return main;
}

// 核对可访问名称、完整编码、启停状态和同资源的归属。
test("权限管理按资源展示独立的动作卡片", async ({ page }) => {
  const main = await openPermissions(page);
  const cards = main.getByRole("article");
  await expect(cards).toHaveCount(3);
  await expect(cards.getByRole("button")).toHaveCount(0);
  await expect(main.getByRole("button", { name: "新建动作" })).toHaveCount(0);
  const users = main.getByRole("region", { name: /\buser\b/ });
  await expect(users.getByRole("article")).toHaveCount(2);
  const read = users.getByRole("article", { name: "查看用户" });
  await expect(read.getByText("user.read")).toBeVisible();
  await expect(read.getByText("已启用")).toBeVisible();
  await expect(users.getByRole("article", { name: "编辑用户" }).getByText("已停用")).toBeVisible();
  const roles = main.getByRole("region", { name: /\brole\b/ });
  await expect(roles.getByRole("article", { name: "查看角色" })).toContainText("role.read");
});

// 收起一组后仍能操作其他分组，键盘焦点留在刚才的标题上。
test("按回车收起资源后可用空格独立展开", async ({ page }) => {
  const main = await openPermissions(page);
  const toggle = main.getByRole("button", { name: /\buser\b/ });
  await expect(toggle).toHaveAttribute("aria-expanded", "true");
  await toggle.press("Enter");
  await expect(toggle).toHaveAttribute("aria-expanded", "false");
  await expect(toggle).toBeFocused();
  await expect(main.getByText("user.read")).toBeHidden();
  await expect(main.getByText("role.read")).toBeVisible();
  await page.keyboard.press("Space");
  await expect(toggle).toHaveAttribute("aria-expanded", "true");
  await expect(main.getByText("user.read")).toBeVisible();
});

// 过滤必须露出命中项，清空条件后恢复过滤前各组独立的折叠选择。
test("搜索和状态筛选临时展开已收起的命中分组", async ({ page }) => {
  const main = await openPermissions(page);
  const toggle = main.getByRole("button", { name: /\buser\b/ });
  const input = main.getByPlaceholder("搜索名称、资源或动作编码");
  const status = main.getByRole("combobox", { name: "动作状态" });
  const update = main.getByRole("article", { name: "编辑用户" });
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-expanded", "false");
  await input.fill("USER.UPDATE");
  await expect(main.getByText("role.read")).toBeHidden();
  await expect(toggle).toHaveAttribute("aria-expanded", "true");
  await expect(update).toBeVisible();
  await status.selectOption("enabled");
  await expect(main.getByText("没有匹配的动作")).toBeVisible();
  await status.selectOption("disabled");
  await input.clear();
  await expect(update).toBeVisible();
  await expect(main.getByRole("article")).toHaveCount(1);
  await status.selectOption("");
  await expect(toggle).toHaveAttribute("aria-expanded", "false");
  await expect(update).toBeHidden();
  await expect(main.getByText("role.read")).toBeVisible();
});

// 宽屏应并排容纳两个相邻短组，单动作资源不独占整行。
test("宽屏下单动作和双动作资源的首张卡片同排且不重叠", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const main = await openPermissions(page);
  const role = await main.getByRole("article", { name: "查看角色" }).boundingBox();
  const user = await main.getByRole("article", { name: "查看用户" }).boundingBox();
  if (!role || !user) throw new Error("未找到两组动作卡片");
  expect(user.y).toBeCloseTo(role.y, 0);
  expect(user.x).toBeGreaterThan(role.x + role.width);
});

// 只有启停权限时，按钮显示当前状态，操作意图可由辅助技术和提示文字读取。
test("启停按钮显示现状，点击后先确认目标与影响", async ({ page }) => {
  const main = await openPermissions(page, ["permission.status"]);
  const read = main.getByRole("article", { name: "查看用户" });
  const disable = read.getByRole("button", { name: "停用", exact: true });
  await expect(read.getByRole("button", { name: "编辑" })).toHaveCount(0);
  expect(await disable.innerText()).toBe("已启用");
  await expect(disable).toHaveAttribute("title", "停用");
  await disable.click();
  const dialog = page.getByRole("dialog", { name: "停用动作" });
  await expect(dialog.getByText("user.read")).toBeVisible();
  await expect(dialog.getByText(/将在下次请求时失去该权限/)).toBeVisible();
  await dialog.getByRole("button", { name: "取消" }).click();
  await expect(disable).toHaveText("已启用");
  const enable = main
    .getByRole("article", { name: "编辑用户" })
    .getByRole("button", { name: "启用", exact: true });
  await expect(enable).toHaveText("已停用");
  await expect(enable).toHaveAttribute("title", "启用");
});
