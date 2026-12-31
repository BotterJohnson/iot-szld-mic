import { expect, test } from "@playwright/test";
import { avatarImages, avatarLink, png } from "./avatar-images";
import { identityGateway, testUser } from "./identity-gateway";

// 桌面直接选择下一行时，不能保留旧账号的敏感资料或授权来源。
test("用户详情允许直接换行且隔离账号和授权来源", async ({ page }) => {
  const { writes } = await identityGateway(page, [
    "user.read",
    "user.update",
    "user.approve",
    "role.read",
    "user.reset_password",
    "permission.preview",
    "user.status",
  ]);
  const first = {
    ...testUser,
    displayName: "林沐远",
    username: "lin.my",
    mobile: "13900006802",
    mobileVerified: true,
  };
  const second = {
    ...testUser,
    id: "0",
    displayName: `周嘉云${"测试账号".repeat(18)}`,
    enabled: false,
    username: "zhou.jy",
  };
  const profile = {
    realName: "林沐远",
    employeeNo: "DC-0186",
    departmentName: "设备研发部",
    jobTitle: "嵌入式工程师",
    email: "lin.my@example.com",
    remark: "",
    avatarKey: "",
  };
  const role = {
    id: "2",
    name: "设备研发工程师",
    code: "dev",
    client: "web",
    enabled: true,
    deviceScope: "selected",
  };
  await page.route(
    "/api/v1/identity/users**",
    // 所有账号和授权数据只来自隔离响应。
    async (route) => {
      const path = new URL(route.request().url()).pathname;
      if (route.request().method() !== "GET" || path.endsWith("/avatar")) return route.fallback();
      const data = path.endsWith("/users")
        ? { items: [first, second], total: 2 }
        : path.endsWith("/roles")
          ? {
              items: path.includes("/0/")
                ? []
                : [
                    { role, direct: true, groups: [] },
                    {
                      role: { ...role, id: "3", code: "ops", name: "设备运维" },
                      direct: false,
                      groups: [{ groupId: "4", groupName: "研发组", enabled: true }],
                    },
                  ],
            }
          : path.endsWith("/0")
            ? { user: second, profile: null }
            : { user: first, profile };
      return route.fulfill({
        json: { code: 0, message: "成功", data, traceId: "0123456789abcdef0123456789abcdef" },
      });
    },
  );
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/identity/users");
  await page.getByRole("button", { name: first.displayName }).click();
  const detail = page.getByRole("dialog", { name: "用户详情" });
  await expect(detail.getByText(first.username, { exact: true })).toBeVisible();
  const next = page.getByRole("button", { name: second.displayName });
  await expect(next).toBeVisible();
  await expect(detail.getByText("设备研发工程师")).toBeVisible();
  await expect(detail.getByText("来自研发组")).toBeVisible();
  await expect(detail.getByText(first.mobile)).toHaveCount(0);
  await page.setViewportSize({ width: 1180, height: 820 });
  await page.emulateMedia({ colorScheme: "dark" });
  const edit = detail.getByRole("button", { name: "编辑资料" });
  const more = detail.getByLabel("更多操作");
  await expect(more).toBeVisible();
  expect((await more.boundingBox())?.y).toBe((await edit.boundingBox())?.y);
  await more.press("Enter");
  await expect(detail.getByRole("button", { name: "禁用账号" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(more).toBeFocused();
  await detail.getByRole("button", { name: "查看完整号码" }).click();
  await expect(detail.getByText(first.mobile)).toBeVisible();
  await next.click();
  await expect(detail.getByText(second.username)).toBeVisible();
  await expect(detail.getByText(first.mobile)).toHaveCount(0);
  await expect(detail.getByRole("button", { name: "审批并启用" })).toBeVisible();
  for (const width of [1180, 320]) {
    await page.setViewportSize({ width, height: 820 });
    await expect(detail.getByText(second.username)).toBeVisible();
    expect(
      await detail.evaluate(
        // 验证长姓名和审批按钮不会造成横向滚动。
        (element) => element.scrollWidth <= element.clientWidth,
      ),
    ).toBe(true);
  }
  await expect(detail.getByText("设备研发工程师")).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(detail).toBeHidden();
  expect(writes).toHaveLength(0);
});

// 编辑期间跨过桌面断点仍保留原表单，不因更换详情容器清空草稿。
test("用户编辑跨宽窄布局保留草稿且只读资料不查角色", async ({ page }) => {
  const { writes, reads } = await identityGateway(page, ["user.read", "user.update"]);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/identity/users");
  await page.getByRole("button", { name: testUser.displayName }).click();
  await page.getByRole("button", { name: "编辑资料" }).click();
  const input = page.getByLabel("显示名称", { exact: true });
  await input.fill("草稿待保存");
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(page.locator(".users-inspector")).toHaveCount(0);
  await expect(input).toHaveValue("草稿待保存");
  expect(writes).toHaveLength(0);
  expect(reads).not.toContain(`web/users/${testUser.id}/roles`);
});

// 头像跨过断点后仍由同一实例持有选图、提交锁和页签关闭保护。
test("头像跨断点保留选图、上传锁及移除确认", async ({ page }) => {
  const images = await avatarImages(page);
  await page.clock.install();
  const { profile } = await identityGateway(page, [
    "user.read",
    "user.update",
    "group.read",
    "account.view",
  ]);
  // 管理对象为本人，同时校验本人和管理入口的不同授权及写入同步。
  profile.userId = testUser.id;
  let reads = 0;
  const methods: string[] = [];
  let release!: () => void;
  const gate = new Promise<void>(
    // 由测试在切换布局后手动确认一次上传。
    (resolve) => {
      release = resolve;
    },
  );
  await page.route(
    `/api/v1/identity/users/${testUser.id}/avatar?client=web`,
    // 拦截指定账号的读写，任何测试数据都不进入真实后端。
    async (route) => {
      const method = route.request().method();
      expect(route.request().headers().authorization).toBe("Bearer mock-qa");
      if (method === "GET") reads++;
      else methods.push(method);
      if (method === "POST") await gate;
      const issued = await page.evaluate(
        // 续签的过期时间以模拟浏览器时间计算。
        () => Math.floor(Date.now() / 1000),
      );
      return route.fulfill({
        json: {
          code: 0,
          message: "成功",
          data:
            method === "DELETE"
              ? { hasAvatar: false }
              : {
                  ...avatarLink(method === "GET" ? `read-${reads}` : method),
                  avatarExpiresAt: issued + 300,
                },
          traceId: "0123456789abcdef0123456789abcdef",
        },
      });
    },
  );
  await page.setViewportSize({ width: 1440, height: 900 });
  // 保留第二个页面，避免工作台对唯一页签的关闭操作直接忽略。
  await page.goto("/identity/groups");
  await page.getByRole("link", { name: "用户管理", exact: true }).click();
  await page.getByRole("button", { name: testUser.displayName }).click();
  const manage = page.getByRole("button", { name: "管理头像" });
  await expect(manage.locator("img")).toHaveAttribute("src", avatarLink("read-1").avatarUrl);
  await page.getByRole("tab", { name: "用户组", exact: true }).click();
  await page.clock.fastForward(301000);
  expect(reads).toBe(1);
  await page.getByRole("tab", { name: "用户管理", exact: true }).click();
  await expect(manage.locator("img")).toHaveAttribute("src", avatarLink("read-2").avatarUrl);
  await manage.click();
  const dialog = page.getByRole("dialog", { name: "管理头像" });
  await dialog
    .locator("input[type=file]")
    .setInputFiles({ name: "avatar.png", mimeType: "image/png", buffer: png });
  const save = dialog.getByRole("button", { name: "保存头像" });
  await expect(save).toBeEnabled();
  await page.setViewportSize({ width: 375, height: 820 });
  await expect(page.getByRole("button", { name: "打开导航" })).toBeVisible();
  await expect(save).toBeEnabled();
  expect(
    await dialog.evaluate(
      // 弹层在窄屏下不得超出可视区域。
      (node) =>
        node.getBoundingClientRect().right <= innerWidth && node.getBoundingClientRect().left >= 0,
    ),
  ).toBe(true);
  const prompts: string[] = [];
  page.on(
    "dialog",
    // 取消放弃草稿的确认，并记录提交中的警告，验证页签保护仍在。
    async (prompt) => {
      prompts.push(prompt.type());
      await prompt.dismiss();
    },
  );
  const closeTab = page.getByRole("button", { name: "关闭用户管理", exact: true });
  await page.setViewportSize({ width: 1440, height: 900 });
  await closeTab.click();
  expect(prompts).toEqual(["confirm"]);
  await page.setViewportSize({ width: 375, height: 820 });
  await save.click();
  await expect
    .poll(
      // 确保已进入实际写入阶段才切换布局。
      () => methods.length,
    )
    .toBe(1);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.keyboard.press("Escape");
  await expect(dialog.getByRole("button", { name: "关闭头像管理" })).toBeDisabled();
  await closeTab.click();
  expect(prompts).toEqual(["confirm", "alert"]);
  await page.setViewportSize({ width: 375, height: 820 });
  release();
  await expect(dialog).toHaveCount(0);
  await expect(manage.locator("img")).toHaveAttribute("src", avatarLink("POST").avatarUrl);
  await expect(manage.locator("img")).toHaveJSProperty("naturalWidth", 1);
  await expect(
    page.getByRole("button", { name: "用户菜单" }).locator(".avatar img"),
  ).toHaveAttribute("src", avatarLink("POST").avatarUrl);
  expect(images.denied).toEqual([]);
  await expect(page.getByRole("dialog", { name: "用户详情" })).toBeVisible();
  await manage.click();
  await dialog.getByRole("button", { name: "移除头像" }).click();
  await page.setViewportSize({ width: 1440, height: 900 });
  const remove = page.getByRole("dialog", { name: "移除头像" });
  await expect(remove.getByRole("button", { name: "确认移除" })).toBeVisible();
  await remove.getByRole("button", { name: "取消" }).click();
  await expect(page.locator(".users-inspector")).toBeVisible();
  expect(methods).toEqual(["POST"]);
});

// 编辑返回后，资料未回查完成前角色动作也应明确禁用。
test("资料回查期间暂停角色入口，回查后允许继续查看", async ({ page }) => {
  await identityGateway(page, ["user.read", "user.update", "role.read"]);
  await page.setViewportSize({ width: 1440, height: 900 });
  // 保留第二个页面，避免工作台对唯一页签的关闭操作直接忽略。
  await page.goto("/identity/groups");
  await page.getByRole("link", { name: "用户管理", exact: true }).click();
  await page.getByRole("button", { name: testUser.displayName }).click();
  await page.getByRole("button", { name: "编辑资料" }).click();
  let release!: () => void;
  const deferred = new Promise<void>(
    // 手动排定资料回查与点击顺序。
    (resolve) => {
      release = resolve;
    },
  );
  await page.route(
    `/api/v1/identity/users/${testUser.id}?client=web`,
    // 暂停第二次资料请求，其余沿用隔离网关。
    async (route) => {
      await deferred;
      return route.fallback();
    },
  );
  await page.getByRole("button", { name: "返回详情" }).click();
  const roles = page.getByRole("button", { name: "查看角色" });
  try {
    await expect(page.getByText("正在更新用户资料…")).toBeVisible();
    await expect(roles).toBeDisabled();
  } finally {
    release();
  }
  await expect(roles).toBeEnabled();
});
