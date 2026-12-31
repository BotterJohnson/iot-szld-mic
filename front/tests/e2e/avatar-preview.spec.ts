import { expect, test } from "@playwright/test";
import { login, mockGateway } from "./gateway";

// 只用测试进程内的合成文件，检查选图校验和临时图像生命周期，不触发真实写入。
test("头像预览拒绝无效文件并在取消后回收图片地址", async ({ page }) => {
  await mockGateway(page);
  await page.goto("/login");
  await login(page);
  await page.getByRole("button", { name: "管理头像" }).click();
  const dialog = page.getByRole("dialog");
  const picker = dialog.locator('input[type="file"]');
  const save = dialog.getByRole("button", { name: "保存头像" });
  for (const [mimeType, buffer, reason] of [
    ["image/svg+xml", Buffer.from("<svg/>"), "仅支持"],
    ["image/jpeg", Buffer.alloc(0), "不能为空"],
    ["image/webp", Buffer.alloc(5 * 1024 * 1024 + 1), "不能超过"],
    ["image/png", Buffer.from("damaged"), "无法读取"],
  ] as const) {
    await picker.setInputFiles({ name: "sample", mimeType, buffer });
    await expect(dialog.getByRole("alert")).toContainText(reason);
    await expect(save).toHaveCount(0);
  }
  const png = Buffer.from(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
    "base64",
  );
  await picker.setInputFiles({ name: "pixel.png", mimeType: "image/png", buffer: png });
  await expect(save).toBeEnabled();
  const url = await dialog.locator("img").getAttribute("src");
  if (!url?.startsWith("blob:")) throw new Error("预览未使用本地临时地址");
  await dialog.getByRole("button", { name: "取消" }).click();
  await expect(dialog).toHaveCount(0);
  const released = await page.evaluate(
    // 只尝试读取本次选图的本地临时地址，关闭后应失效。
    async (url) => {
      try {
        await fetch(url);
        return false;
      } catch {
        return true;
      }
    },
    url,
  );
  expect(released).toBe(true);
});
