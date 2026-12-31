import { expect, type Page, test } from "@playwright/test";
import { avatarImages, avatarLink, png } from "./avatar-images";
import { login, logout, mockGateway } from "./gateway";

const file = { name: "pixel.png", mimeType: "image/png", buffer: png };
const traceId = "0123456789abcdef0123456789abcdef";
const target = "-9223372036854775808";
const accountPath = "/api/v1/account/avatar";
const usersPath = "/api/v1/identity/users";

// 仅在本机开发页面模拟网关，拦截全部 API，未声明的请求不向后端透传。
async function openAvatar(
  page: Page,
  reader = false,
  existing: boolean | "legacy" = false,
  broken = false,
) {
  const images = await avatarImages(page);
  images.broken = broken;
  const permissions = reader ? ["user.read"] : ["account.view"];
  const path = reader ? "/identity/users" : "/account";
  const profile = {
    userId: "7",
    username: "avatar",
    displayName: "林青",
    avatarUrl: "",
    avatarExpiresAt: 0,
    permissions,
    roles: [],
    menus: [
      {
        code: reader ? "m3_users" : "account",
        title: reader ? "用户管理" : "个人主页",
        route: path,
        parentCode: "",
        kind: "page",
        icon: "",
        sortOrder: 1,
      },
    ],
  };
  const user = {
    id: target,
    client: "web",
    displayName: "测试账号",
    username: "sample",
    mobile: "",
    enabled: true,
    mobileVerified: false,
  };
  const state = {
    reads: 0,
    otherReads: 0,
    hasAvatar: existing,
    images,
    uploads: 0,
    removals: 0,
    unexpected: [] as string[],
  };
  await page.route(
    "**/api/**",
    // 只接受模拟令牌并逐项核对头像请求目标、方法与文件字段。
    async (route) => {
      const req = route.request();
      const url = new URL(req.url());
      // Vite 的 /src/api/ 是前端模块路径，仍由本地静态资源规则校验。
      if (!url.pathname.startsWith("/api/")) return route.fallback();
      const method = req.method();
      const now = Math.floor(Date.now() / 1000);
      let data: unknown;
      if (url.pathname === "/api/v1/auth/restore" && method === "POST") {
        data = {
          profile,
          accessToken: "fake.avatar",
          accessExpiresAt: now + 900,
          sessionExpiresAt: now + 3600,
        };
      } else if (req.headers().authorization !== "Bearer fake.avatar") {
        state.unexpected.push("无效鉴权");
        return route.abort();
      } else if (url.pathname === "/api/v1/account/me" && method === "GET") data = profile;
      else if (!reader && url.pathname === accountPath && !url.search) {
        if (method === "GET") {
          state.reads++;
          if (state.hasAvatar) {
            const data = avatarLink(state.uploads ? "uploaded" : "self-1");
            if (state.hasAvatar === "legacy") data.avatarUrl = "";
            return route.fulfill({ json: { code: 0, message: "OK", traceId, data } });
          }
          return route.fulfill({
            status: 404,
            json: { code: 404, message: "资源不存在", traceId, data: null },
          });
        }
        if (method === "POST") {
          state.uploads++;
          const contentType = req.headers()["content-type"] ?? "";
          expect(contentType).toMatch(/^multipart\/form-data; boundary=/);
          const body = new Response(new Uint8Array(req.postDataBuffer() ?? []), {
            headers: { "content-type": contentType },
          });
          const fields = await body.formData();
          expect([...fields.keys()]).toEqual(["file"]);
          const image = fields.get("file");
          if (!image || typeof image === "string") throw Error("未收到头像文件");
          expect(image.type).toBe("image/png");
          expect(Buffer.from(await image.arrayBuffer())).toEqual(png);
          state.hasAvatar = true;
        } else if (method === "DELETE") {
          state.removals++;
          state.hasAvatar = false;
        } else return route.abort();
        data = state.hasAvatar ? avatarLink("uploaded") : { hasAvatar: false };
      } else if (
        reader &&
        method === "GET" &&
        url.searchParams.get("client") === "web" &&
        url.pathname === usersPath
      )
        data = { items: [user], total: 1 };
      else if (
        reader &&
        method === "GET" &&
        url.search === "?client=web" &&
        url.pathname === `${usersPath}/${target}`
      )
        data = { user, profile: null };
      else if (
        reader &&
        method === "GET" &&
        url.search === "?client=web" &&
        url.pathname === `${usersPath}/${target}/avatar`
      ) {
        state.otherReads++;
        data = avatarLink("reader");
      } else {
        state.unexpected.push(`${method} ${url.pathname}`);
        return route.abort();
      }
      return route.fulfill({ json: { code: 0, message: "OK", traceId, data } });
    },
  );
  await page.goto(`http://127.0.0.1:5173${path}`);
  return state;
}

// 个人主页与侧栏共享同一份受保护图片，取消不写入，移除必须确认。
test("本人头像从首字到上传再到确认移除，侧栏同步更新", async ({ page }) => {
  const state = await openAvatar(page);
  const top = page.getByRole("button", { name: "用户菜单" }).locator(".avatar");
  const manage = page.getByRole("button", { name: "管理头像" });
  await expect(manage).toBeVisible();
  await expect(top).toHaveText("林");
  const dialog = page.getByRole("dialog");
  await manage.click();
  await dialog.locator("input[type=file]").setInputFiles(file);
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  expect(state.uploads).toBe(0);
  expect(state.reads).toBe(1);
  await manage.click();
  await dialog.locator("input[type=file]").setInputFiles(file);
  await dialog.getByRole("button", { name: "保存头像" }).click();
  await expect(top.locator("img")).toBeVisible();
  await expect(top.locator("img")).toHaveJSProperty("naturalWidth", 1);
  await expect(page.locator("main .avatar img")).toBeVisible();
  expect(state.uploads).toBe(1);
  // 上传直接使用新链接，避免回查覆盖刚提交的头像。
  expect(state.reads).toBe(1);
  await expect(top.locator("img")).toHaveAttribute("src", avatarLink("uploaded").avatarUrl);
  await expect(manage.locator("img")).toHaveAttribute("src", avatarLink("uploaded").avatarUrl);
  await page.reload();
  await expect(top.locator("img")).toHaveAttribute("src", avatarLink("uploaded").avatarUrl);
  await expect(manage.locator("img")).toHaveJSProperty("naturalWidth", 1);
  expect(state.reads).toBe(2);
  await manage.click();
  await dialog.getByRole("button", { name: "移除头像", exact: true }).click();
  const confirm = dialog.getByRole("button", { name: "确认移除" });
  await expect(confirm).toBeVisible();
  expect(state.removals).toBe(0);
  await confirm.click();
  await expect(top).toHaveText("林");
  await expect(page.locator("main .avatar img")).toHaveCount(0);
  expect(state.removals).toBe(1);
  await page.reload();
  await expect(top).toHaveText("林");
  await expect
    .poll(
      // 重新登录态恢复后应按删除结果展示默认头像。
      () => state.reads,
    )
    .toBe(3);
  await expect(page.locator(".avatar img")).toHaveCount(0);
  expect(state.images.denied).toEqual([]);
  expect(state.unexpected).toEqual([]);
});

// 只读管理员只可查看目标图片，不能借详情入口更改他人头像。
test("用户详情只读时以字符串编号读取指定头像，不提供编辑入口", async ({ page }) => {
  const state = await openAvatar(page, true);
  await page.getByRole("button", { name: "测试账号", exact: true }).click();
  const detail = page.getByRole("dialog", { name: "用户详情" });
  await expect(detail.locator(".avatar img")).toHaveJSProperty("naturalWidth", 1);
  await expect(detail.getByRole("button", { name: /管理头像|移除头像|保存头像/ })).toHaveCount(0);
  await expect(detail.locator("input[type=file]")).toHaveCount(0);
  expect(state.otherReads).toBe(1);
  expect(state.images.requests).toContain(avatarLink("reader").avatarUrl);
  expect(state.images.denied).toEqual([]);
  expect(state.unexpected).toEqual([]);
});

// 有头像时管理弹窗必须显示网关链接中的图片，不报响应异常。
test("已有头像在管理弹窗中正确显示", async ({ page }) => {
  const state = await openAvatar(page, false, true);
  await page.getByRole("button", { name: "管理头像" }).click();
  const dialog = page.getByRole("dialog", { name: "管理头像" });
  await expect(dialog).not.toContainText(/读取头像失败|头像响应异常/);
  await expect(dialog.locator(".avatar img")).toHaveJSProperty("naturalWidth", 1);
  await expect(dialog.locator(".avatar img")).toHaveAttribute(
    "src",
    avatarLink("self-1").avatarUrl,
  );
  expect(state.images.denied).toEqual([]);
  expect(state.images.requests).toContain(avatarLink("self-1").avatarUrl);
});

// 模拟链接失效后只自动重读一次，人工重试核对当前链接，不重放上传。
test("头像图片持续失效时允许重新读取且无重试循环", async ({ page }) => {
  const state = await openAvatar(page, false, true, true);
  await page.getByRole("button", { name: "管理头像" }).click();
  const dialog = page.getByRole("dialog", { name: "管理头像" });
  const retry = dialog.getByRole("button", { name: "重新读取" });
  await expect(retry).toBeVisible();
  expect(state.reads).toBe(2);
  state.images.broken = false;
  await retry.click();
  await expect(dialog.locator(".avatar img")).toHaveJSProperty("naturalWidth", 1);
  await expect(retry).toHaveCount(0);
  expect(state.reads).toBe(3);
  expect(state.images.denied).toEqual([]);
  expect(state.uploads + state.removals).toBe(0);
});

// 同一页面退出再登录，长期链接不得残留在新账号的界面或浏览器存储。
test("退出后切换无头像账号，清除原图片且不持久化链接", async ({ page }) => {
  const images = await avatarImages(page);
  await mockGateway(page);
  const link = avatarLink("admin");
  await page.route(
    accountPath,
    // 只给第一位模拟用户设置头像，第二位使用网关默认的未设置响应。
    (route) => {
      const req = route.request();
      if (req.method() !== "GET" || req.headers().authorization !== "Bearer mock-access-admin")
        return route.fallback();
      return route.fulfill({ json: { code: 0, message: "OK", data: link, traceId } });
    },
  );
  await page.goto("/login");
  await login(page);
  const top = page.getByRole("button", { name: "用户菜单" }).locator(".avatar");
  await expect(top.locator("img")).toHaveJSProperty("naturalWidth", 1);
  await expect(top.locator("img")).toHaveAttribute("src", link.avatarUrl);
  expect(
    await page.evaluate(
      // 只返回是否含测试地址，不输出任何会话内容。
      () => JSON.stringify([localStorage, sessionStorage]).includes("avatar.invalid"),
    ),
  ).toBe(false);
  await logout(page);
  await expect(page.locator('img[src*="avatar.invalid"]')).toHaveCount(0);
  await login(page, "reader");
  await expect(top).toHaveText("只");
  await expect(page.locator(".avatar img")).toHaveCount(0);
  expect(images.denied).toEqual([]);
});

// 只有历史绑定时显示姓名首字，允许管理，但不能加载空地址。
test("历史头像没有公开链接时仍可移除或重新上传", async ({ page }) => {
  const state = await openAvatar(page, false, "legacy");
  const manage = page.getByRole("button", { name: "管理头像" });
  await manage.click();
  const dialog = page.getByRole("dialog", { name: "管理头像" });
  await expect(dialog).toContainText("旧头像暂无可用链接");
  await expect(dialog.getByRole("button", { name: "移除头像" })).toBeVisible();
  await expect(dialog.getByRole("alert")).toHaveCount(0);
  await expect(dialog.locator(".avatar")).toHaveText("林");
  await expect(page.locator(".avatar img")).toHaveCount(0);
  expect(state.images.requests).toEqual([]);
  await dialog.locator("input[type=file]").setInputFiles(file);
  await dialog.getByRole("button", { name: "保存头像" }).click();
  await expect(manage.locator("img")).toHaveAttribute("src", avatarLink("uploaded").avatarUrl);
  expect(state.reads).toBe(1);
  expect(state.uploads).toBe(1);
  expect(state.images.denied).toEqual([]);
});

// 超过旧链接的五分钟期限后，侧栏和个人主页应继续复用同一份头像。
test("长期头像不按时间续签", async ({ page }) => {
  await page.clock.install();
  const state = await openAvatar(page, false, true);
  const top = page.getByRole("button", { name: "用户菜单" }).locator(".avatar img");
  const home = page.getByRole("button", { name: "管理头像" }).locator("img");
  await expect(top).toHaveJSProperty("naturalWidth", 1);
  await expect(home).toHaveAttribute("src", avatarLink("self-1").avatarUrl);
  await page.clock.fastForward(360000);
  await expect(top).toHaveAttribute("src", avatarLink("self-1").avatarUrl);
  await expect(home).toHaveAttribute("src", avatarLink("self-1").avatarUrl);
  await expect(home).toHaveJSProperty("naturalWidth", 1);
  expect(state.reads).toBe(1);
  expect(state.images.denied).toEqual([]);
  expect(state.unexpected).toEqual([]);
});
