import { expect, type Page, type Request, test } from "@playwright/test";
import { mockCaptcha, selectMockPoints } from "./captcha";

test.use({ hasTouch: true });

const traceId = "1234567890abcdef1234567890abcdef";
const password = "模拟口令";
const username = "mock-registration";

// 只允许匿名会话检查和注册，其他动作全部拦截并保留计数，避免误触真实网关。
async function registration(page: Page, status: 200 | 400 | 409 | 429 = 200) {
  const submissions: Request[] = [];
  await page.route(
    "/api/**",
    // 每次请求都按固定结果响应，以便发现自动重试和擅自登录。
    async (route) => {
      const request = route.request();
      const path = new URL(request.url()).pathname;
      if (path === "/api/v1/auth/restore") {
        return route.fulfill({
          status: 401,
          json: { code: 401, message: "未登录或凭证无效", data: null, traceId },
        });
      }
      submissions.push(request);
      if (path !== "/api/v1/auth/register") return route.abort();
      return route.fulfill({
        status,
        json: {
          code: status === 200 ? 0 : status,
          message: status === 200 ? "OK" : "服务端内部错误详情",
          data: status === 200 ? { pendingApproval: true } : null,
          traceId,
        },
      });
    },
  );
  const { challenges } = await mockCaptcha(page, "register");
  return { submissions, challenges };
}

// 在实际页面填写表单，确认密码使用独立控件，可单独制造两次输入不一致的情况。
async function fill(page: Page, name = username, secret = password, confirmation = secret) {
  await page.getByLabel("用户名", { exact: true }).fill(name);
  await page.getByLabel("密码", { exact: true }).fill(secret);
  await page.getByLabel("确认密码", { exact: true }).fill(confirmation);
}

// 四个汉字正好是十二个 UTF-8 字节，覆盖窄屏键盘提交和最短有效密码。
test("窄屏从登录进入注册，成功只提示等待管理员授权", async ({ page }) => {
  const { submissions, challenges } = await registration(page);
  await page.setViewportSize({ width: 375, height: 667 });
  await page.goto("/login");
  await page.getByRole("link", { name: "注册账号" }).press("Enter");
  await expect(page).toHaveURL("/register");
  await expect(page.getByRole("heading", { name: "注册账号" })).toBeVisible();
  await fill(page);
  const fits = await page.evaluate(
    // 检查整个页面是否需要横向滚动。
    () => document.documentElement.scrollWidth <= innerWidth,
  );
  expect(fits).toBe(true);
  await page.getByRole("button", { name: "提交注册" }).press("Enter");
  await selectMockPoints(page, true);
  await expect(page.getByRole("heading", { name: "注册申请已提交" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "注册申请已提交" })).toBeFocused();
  await expect(page.getByText(/管理员.*授权/)).toBeVisible();
  await expect(page.getByRole("button", { name: "用户菜单" })).toHaveCount(0);
  await expect(page.locator('input[type="password"]')).toHaveCount(0);
  await expect(page).toHaveURL("/register");
  await checkPrivacy(page);
  await page.getByRole("link", { name: "返回登录" }).press("Enter");
  await expect(page).toHaveURL("/login");
  await expect(page.getByLabel("密码", { exact: true })).toHaveValue("");
  expect(submissions).toHaveLength(1);
  const [request] = submissions;
  if (!request) throw new Error("未收到注册申请");
  expect(request.method()).toBe("POST");
  expect(new URL(request.url()).search).toBe("");
  expect(request.headers().authorization).toBeUndefined();
  expect(request.headers()["content-type"]).toContain("application/json");
  expect(challenges).toHaveLength(1);
  const body: { points: { x: number; y: number }[] } = request.postDataJSON();
  expect(body).toEqual({
    username,
    password,
    confirmPassword: password,
    challengeId: challenges[0],
    points: body.points,
  });
  expect(body.points).toHaveLength(3);
  for (const [index, [x, y]] of (
    [
      [43, 98],
      [147, 208],
      [271, 129],
    ] as const
  ).entries()) {
    const point = body.points[index];
    if (!point) throw new Error("缺少触摸坐标");
    expect(Number.isInteger(point.x) && Number.isInteger(point.y)).toBe(true);
    // 触摸事件会将屏幕像素取整，允许窄屏反算时相差两个逻辑像素。
    expect(Math.abs(point.x - x)).toBeLessThanOrEqual(2);
    expect(Math.abs(point.y - y)).toBeLessThanOrEqual(2);
  }
  await checkPrivacy(page);
});

// 申请流程不能把口令写进 URL、浏览器持久存储、页面提示，也不能创建登录会话。
async function checkPrivacy(page: Page) {
  const visible = await page.evaluate(
    // 只读取隔离浏览器中的页面和存储，检查模拟密码是否出现在表单之外。
    () => JSON.stringify([document.body.textContent, location.href, localStorage, sessionStorage]),
  );
  expect(visible).not.toContain(password);
  expect(visible).not.toContain("服务端内部错误详情");
  expect(await page.context().cookies()).toHaveLength(0);
}

// 本地校验应在提交前拦下非法输入并定位到出错项，用户名与口令使用不同的长度单位。
test("注册校验不发送请求，键盘焦点定位首个错误字段", async ({ page }) => {
  const { submissions, challenges } = await registration(page);
  await page.goto("/register");
  const submit = page.getByRole("button", { name: "提交注册" });
  for (const name of ["", " leading", "trailing ", "字".repeat(65)]) {
    await fill(page, name);
    await submit.click();
    await expect(page.getByLabel("用户名", { exact: true })).toBeFocused();
  }
  for (const secret of ["x".repeat(11), "字".repeat(86), " ".repeat(12)]) {
    await fill(page, username, secret);
    await submit.click();
    await expect(page.getByLabel("密码", { exact: true })).toBeFocused();
  }
  await fill(page, username, password, "另一组口令");
  await submit.click();
  await expect(page.getByRole("alert")).toContainText("不一致");
  await expect(page.getByLabel("确认密码", { exact: true })).toBeFocused();
  await page.getByRole("link", { name: "返回登录" }).click();
  await expect(page).toHaveURL("/login");
  expect(submissions).toHaveLength(0);
  expect(challenges).toHaveLength(0);
});

for (const status of [400, 409, 429] as const) {
  // 账户冲突允许重新填写用户名，限流需稍后再试；服务端失败后两处口令均清空并恢复掩码。
  test(`注册返回 ${status} 后提示原因、清空口令且不自动重试`, async ({ page }) => {
    const { submissions, challenges } = await registration(page, status);
    await page.goto("/register");
    await fill(page);
    await page.getByRole("button", { name: "显示密码", exact: true }).click();
    await page.getByRole("button", { name: "显示确认密码", exact: true }).click();
    await page.getByRole("button", { name: "提交注册" }).click();
    await selectMockPoints(page);
    const alert = page.getByRole("alert");
    await expect(alert).toContainText({ 400: /图形验证失败/, 409: /不可用/, 429: /频繁/ }[status]);
    await expect(alert).toContainText(traceId);
    for (const label of ["密码", "确认密码"]) {
      const input = page.getByLabel(label, { exact: true });
      await expect(input).toHaveValue("");
      await expect(input).toHaveAttribute("type", "password");
    }
    await expect(
      page.getByLabel(status === 409 ? "用户名" : "密码", { exact: true }),
    ).toBeFocused();
    await checkPrivacy(page);
    expect(submissions).toHaveLength(1);
    expect(challenges).toHaveLength(1);
  });
}
