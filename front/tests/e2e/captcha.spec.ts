import { expect, type Page, test } from "@playwright/test";
import { selectMockPoints } from "./captcha";
import { mockGateway } from "./gateway";

// 从真实表单交互打开模拟图形，验证提交前仍未发送账号或密码。
async function openChallenge(page: Page) {
  const state = await mockGateway(page);
  await page.goto("/login");
  await page.getByLabel("用户名", { exact: true }).fill("admin");
  await page.getByLabel("密码", { exact: true }).fill("mock-pass");
  await page.getByRole("button", { name: "登录", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "请按顺序点击图中图标" });
  await expect(dialog).toBeVisible();
  await expect(dialog.getByAltText("图形验证")).toBeVisible();
  await expect(dialog.getByRole("button", { name: "图形验证" })).toBeFocused();
  expect(state.submissions).toHaveLength(0);
  return state;
}

// 键盘普通步长为五像素，按住 Shift 时精调一像素；第三次回车直接提交一次。
test("登录图形可用键盘精调，第三点自动提交", async ({ page }) => {
  const { submissions, challenges } = await openChallenge(page);
  await page.keyboard.press("Enter");
  await expect(page.getByText("已选 1 / 3")).toBeVisible();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("Enter");
  await expect(page.getByText("已选 2 / 3")).toBeVisible();
  await expect(page.getByRole("dialog").getByText("1", { exact: true })).toBeVisible();
  await expect(page.getByRole("dialog").getByText("2", { exact: true })).toBeVisible();
  expect(submissions).toHaveLength(0);
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "用户菜单" })).toBeVisible();
  expect(challenges).toHaveLength(1);
  expect(submissions).toHaveLength(1);
  expect(submissions[0]?.postDataJSON()).toEqual({
    username: "admin",
    password: "mock-pass",
    challengeId: challenges[0],
    points: [
      { x: 160, y: 150 },
      { x: 165, y: 150 },
      { x: 165, y: 151 },
    ],
  });
});

// 提示带不能选点，撤销只删除末点，换图后必须从首点重新开始。
test("验证提示带、撤销和换图不会提前提交", async ({ page }) => {
  const { submissions, challenges, previousIds } = await openChallenge(page);
  const img = page.getByAltText("图形验证");
  await img.scrollIntoViewIfNeeded();
  const bounds = await img.boundingBox();
  if (!bounds) throw new Error("未渲染测试画布");
  await page.mouse.click(bounds.x + bounds.width / 2, bounds.y + bounds.height / 8);
  await expect(page.getByText("已选 0 / 3")).toBeVisible();
  await page.mouse.click(bounds.x + bounds.width / 4, bounds.y + bounds.height / 2);
  await expect(page.getByText("已选 1 / 3")).toBeVisible();
  await page.mouse.click(bounds.x + bounds.width / 2, bounds.y + bounds.height / 2);
  await expect(page.getByText("已选 2 / 3")).toBeVisible();
  await page.getByRole("button", { name: "撤销" }).click();
  await expect(page.getByText("已选 1 / 3")).toBeVisible();
  await page.getByRole("button", { name: "换一张" }).click();
  await expect(page.getByText("已选 0 / 3")).toBeVisible();
  expect(submissions).toHaveLength(0);
  await selectMockPoints(page);
  await expect(page.getByRole("button", { name: "用户菜单" })).toBeVisible();
  expect(previousIds).toEqual([null, challenges[0]]);
  expect(submissions).toHaveLength(1);
  expect(submissions[0]?.postDataJSON().challengeId).toBe(challenges[1]);
});

// 过期后不能沿用旧点位，手动请求的新图解码失败也不得自动提交或自动重试。
test("过期和图片加载失败允许关闭，不重放登录", async ({ page }) => {
  await page.clock.install();
  const { submissions, challenges, control } = await openChallenge(page);
  await page.keyboard.press("Enter");
  await expect(page.getByText("已选 1 / 3")).toBeVisible();
  await page.clock.fastForward(121000);
  await expect(page.getByText("验证已过期，请换一张")).toBeVisible();
  control.failImage = true;
  await page.getByRole("button", { name: "换一张" }).click();
  await expect(page.getByText("验证图片加载失败，请换一张")).toBeVisible();
  await page.getByRole("button", { name: "关闭验证" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "登录", exact: true })).toBeFocused();
  expect(submissions).toHaveLength(0);
  expect(challenges).toHaveLength(2);
});

// 表单未通过本地校验时既不能发送凭据，也不能签发图形挑战。
test("非法登录输入不打开图形验证", async ({ page }) => {
  const { submissions, challenges } = await mockGateway(page);
  await page.goto("/login");
  await page.getByLabel("用户名", { exact: true }).fill("admin");
  await page.getByLabel("密码", { exact: true }).fill("a".repeat(257));
  await page.getByRole("button", { name: "登录", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("256");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  expect(submissions).toHaveLength(0);
  expect(challenges).toHaveLength(0);
});
