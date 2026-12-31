import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import type { LoginRecord } from "../../src/api/session";
import { logout } from "./gateway";

// 真实联调必须由本机测试人员手动完成图形验证，默认无头运行不会访问真实接口。
const interactive = process.env.M2_LIVE === "1" && process.env.HEADLESS === "false";
test.use({ headless: !interactive });

// 只允许四类隔离测试账号。
type Actor = "admin" | "user" | "restricted" | "disabled";
const records = "/api/v1/account/login-records";

// 凭证只在显式联调时从本机隔离账号文件读取。原始异常可能带有文件内容，交由外层统一脱敏。
async function submit(page: Page, actor: Actor, invalid = false) {
  const accounts: { username: string; password: string }[] = JSON.parse(
    readFileSync(new URL("../../../.local/m2-accounts.json", import.meta.url), "utf8"),
  );
  const account = accounts.find(
    // 仅允许使用指定的隔离账号。
    (item) => item.username === `m2_${actor}`,
  );
  if (!account?.password) throw new Error("缺少隔离账号");
  await page.getByLabel("用户名", { exact: true }).fill(account.username);
  await page
    .getByLabel("密码", { exact: true })
    .fill(invalid ? "invalid-mock-input" : account.password);
  await page.getByRole("button", { name: "登录", exact: true }).click();
  await expect(page.getByRole("dialog", { name: "请按顺序点击图中图标" })).toBeVisible();
  // 人工点选完成后再继续验证登录响应。超时或选错即停止，不重放表单。
  const result = await page.waitForResponse("/api/v1/auth/login", { timeout: 120000 });
  if (invalid || actor === "disabled") {
    expect([401, 403]).toContain(result.status());
    const failure: { traceId: string } = await result.json();
    expect(/^[a-f0-9]{32}$/i.test(failure.traceId)).toBe(true);
    await expect(page.getByRole("alert")).toContainText(failure.traceId);
    await expect(page.getByRole("button", { name: "用户菜单" })).toHaveCount(0);
    return "";
  }
  expect(result.status()).toBe(200);
  await expect(page.getByRole("button", { name: "用户菜单" })).toBeVisible();
  const [restored] = await Promise.all([
    page.waitForResponse("/api/v1/auth/restore", { timeout: 10000 }),
    page.reload(),
  ]);
  expect(restored.status()).toBe(200);
  await expect(page.getByRole("button", { name: "用户菜单" })).toBeVisible();
  const grant: { data: { accessToken: string; profile: { username: string } } } =
    await restored.json();
  if (
    !grant.data.accessToken ||
    grant.data.profile.username !== account.username ||
    "sessionToken" in grant.data
  )
    throw new Error("会话恢复结果异常");
  return grant.data.accessToken;
}

// 界面退出时须获得网关注销确认，单纯返回登录页不能说明服务端已注销。
async function checkLogout(page: Page) {
  const [result] = await Promise.all([
    page.waitForResponse("/api/v1/auth/logout", { timeout: 10000 }),
    logout(page),
  ]);
  expect(result.status()).toBe(200);
  const reply: { data: { loggedOut: boolean } } = await result.json();
  expect(reply.data.loggedOut).toBe(true);
  expect(
    (await page.context().cookies()).some(
      // 浏览器不应再携带原账号的会话 Cookie。
      (cookie) => cookie.name === "iot_session",
    ),
  ).toBe(false);
}

// 从界面实际恢复响应获取当前令牌，仅在内存中使用，直接检查网关能否拒绝绕过按钮的读取。
async function denied(page: Page, path: string, token: string) {
  const response = await page.request.get(path, {
    headers: { Authorization: `Bearer ${token}` },
    maxRedirects: 0,
  });
  expect(response.status()).toBe(403);
  const failure: { data: null; code: number } = await response.json();
  expect(failure.code !== 0 && failure.data === null).toBe(true);
}

// 观察登录记录真实响应，普通列表不得包含来源网段，有权限时另行请求脱敏值。
async function checkRecords(page: Page, source: boolean) {
  const [result] = await Promise.all([
    page.waitForResponse(source ? `${records}/sources` : records, { timeout: 10000 }),
    source
      ? page.getByRole("button", { name: "显示来源网段" }).click()
      : page.getByRole("link", { name: "登录记录" }).click(),
  ]);
  expect(result.status()).toBe(200);
  const { data }: { data: { items: LoginRecord[] } } = await result.json();
  expect(data.items.length).toBeGreaterThan(0);
  await expect(page.getByRole("table")).toBeVisible();
  await expect(page.getByRole("columnheader", { name: "来源网段" })).toHaveCount(source ? 1 : 0);
  let masked = false;
  for (const item of data.items) {
    if (!source) expect("sourceNetwork" in item).toBe(false);
    else if (item.sourceNetwork) {
      // 历史记录允许缺省来源，本次登录至少要有一条按网关规则脱敏的网段。
      expect(/^(?:(?:\d{1,3}\.){3}0\/24|[a-f0-9:]*::\/64)$/i.test(item.sourceNetwork)).toBe(true);
      masked = true;
    }
  }
  if (source) expect(masked).toBe(true);
}

// 仅在已获授权的本地链路运行。共用标签页验证退出隔离，错误只保留失败步骤。
test("真实网关登录、恢复、受限字段、越权拒绝与退出", async ({ page }, testInfo) => {
  test.setTimeout(690000);
  let step = "核对本地联调条件";
  try {
    const { trace, video, screenshot } = testInfo.project.use;
    if (
      !interactive ||
      process.env.DEBUG ||
      process.env.PWDEBUG ||
      trace !== "off" ||
      video !== "off" ||
      screenshot !== "off"
    )
      throw new Error("联调条件不满足");
    await page.goto("/login");
    step = "管理员登录并恢复";
    await submit(page, "admin");
    step = "管理员读取登录记录和脱敏来源";
    await checkRecords(page, false);
    await checkRecords(page, true);
    await checkLogout(page);
    step = "只读账号查询列表且无法读取来源";
    const reader = await submit(page, "user");
    await checkRecords(page, false);
    await expect(page.getByRole("button", { name: "显示来源网段" })).toHaveCount(0);
    await denied(page, `${records}/sources`, reader);
    await checkLogout(page);
    step = "受限账号导航、直接请求和直达链接均无权";
    const limited = await submit(page, "restricted");
    await expect(page.getByRole("link", { name: "登录记录" })).toHaveCount(0);
    await denied(page, records, limited);
    await page.goto("/account/login-records");
    await expect(page.getByText("无权访问此页面")).toBeVisible();
    await checkLogout(page);
    step = "禁用账号拒绝登录";
    await submit(page, "disabled");
    step = "错误凭证拒绝登录";
    await submit(page, "user", true);
  } catch {
    throw new Error(`真实联调失败，步骤为「${step}」`);
  }
});
