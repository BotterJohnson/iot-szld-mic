import { expect, type Page, test } from "@playwright/test";

// 所有网关请求只在浏览器中模拟，记录异常越权查询和实际写入。
async function openGroups(page: Page, permissions: string[]) {
  const writes: unknown[] = [];
  const unexpected: string[] = [];
  const profile = {
    userId: "1",
    username: "tester",
    displayName: "测试员",
    permissions,
    roles: [],
    menus: [
      {
        code: "m3_groups",
        kind: "page",
        title: "用户组",
        route: "/identity/groups",
        parentCode: "",
        icon: "",
        sortOrder: 1,
      },
    ],
  };
  const now = Math.floor(Date.now() / 1000);
  const path = "/api/v1/identity/groups";
  await page.route(
    "/api/**",
    // 严格区分原始清单、候选页和全量提交。
    async (route) => {
      const req = route.request();
      const url = new URL(req.url());
      const method = req.method();
      let data: unknown;
      if (url.pathname === "/api/v1/auth/restore")
        data = {
          profile,
          accessToken: "mock.token",
          accessExpiresAt: now + 600,
          sessionExpiresAt: now + 3600,
        };
      else if (url.pathname === "/api/v1/account/me")
        data = writes.length ? { ...profile, roles: ["reviewer"] } : profile;
      else if (
        url.pathname === path &&
        method === "GET" &&
        url.searchParams.get("client") === "web"
      )
        data = {
          items: [
            {
              client: "web",
              id: "5",
              parentId: "",
              name: "质检组",
              code: "qa",
              enabled: true,
              memberCount: 1,
            },
          ],
        };
      else if (url.pathname === `${path}/5/members` && method === "GET")
        data = { userIds: ["-9223372036854775807"] };
      else if (url.pathname === `${path}/5/members` && method === "PUT") {
        writes.push(req.postDataJSON());
        data = { id: "5" };
      } else if (url.pathname === "/api/v1/identity/users" && permissions.includes("user.read")) {
        const size = Number(url.searchParams.get("pageSize"));
        const start = (Number(url.searchParams.get("page")) - 1) * size;
        const items = Array.from(
          { length: size + 1 },
          // 跨两页构造连续账号。
          (_, index) => ({
            client: "web",
            id: String(index + 1),
            displayName: `测试账号${index + 1}`,
            username: `user${index + 1}`,
            enabled: true,
            mobile: "",
            mobileVerified: false,
          }),
        );
        data = { items: items.slice(start, start + size), total: items.length };
      } else {
        unexpected.push(url.pathname);
        return route.abort();
      }
      await route.fulfill({
        json: { data, code: 0, message: "OK", traceId: "0123456789abcdef0123456789abcdef" },
      });
    },
  );
  await page.goto("/identity/groups");
  await page.getByRole("button", { name: "成员", exact: true }).click();
  return { writes, unexpected };
}

// 用窄屏深色模式检查只读面板和键盘退出。
test("只读组用户不查询账号或显示写操作", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  const { unexpected, writes } = await openGroups(page, ["group.read"]);
  await expect(page.getByText("-9223372036854775807", { exact: true })).toBeVisible();
  await expect(page.getByRole("checkbox")).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("button", { name: /编辑|停用|小程序|新建用户组|角色/ })).toHaveCount(
    0,
  );
  expect(unexpected).toEqual([]);
  expect(writes).toEqual([]);
});

// 任何一页的选择均不得清除原有成员，确认前允许返回修改。
test("两页新增成员，核对后只提交一次完整清单", async ({ page }) => {
  const { writes, unexpected } = await openGroups(page, [
    "group.read",
    "group.members",
    "user.read",
  ]);
  const dialog = page.getByRole("dialog");
  await dialog
    .getByRole("checkbox", { name: /测试账号1 / })
    .first()
    .check();
  await dialog.getByRole("button", { name: "下一页" }).click();
  await dialog.getByRole("checkbox", { name: "测试账号11 11", exact: true }).check();
  await dialog.getByRole("button", { name: "核对变更" }).click();
  expect(writes).toEqual([]);
  const refresh = page.waitForResponse("**/api/v1/account/me", { timeout: 4000 });
  await dialog.getByRole("button", { name: "确认保存" }).click();
  await refresh;
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText("直属成员已更新")).toBeVisible();
  expect(writes).toEqual([{ client: "web", userIds: ["-9223372036854775807", "1", "11"] }]);
  expect(unexpected).toEqual([]);
});
