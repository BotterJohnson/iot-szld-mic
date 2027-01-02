import { expect, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const group = { id: "0", code: "display", name: "界面显示", enabled: true, sortOrder: 0 };
const groups = { items: [group], total: 1 };

// 停用条目能回显历史，业务选项从另一个接口读取。
test("字典联动类型、当前选项与历史值", async ({ page }) => {
  const item = {
    id: "-5",
    typeId: "0",
    value: "old",
    label: "旧标签",
    color: "#f18533",
    sortOrder: 0,
    enabled: false,
    typeEnabled: true,
  };
  const requests = await businessGateway(
    page,
    { "/platform/dictionaries": "数据字典" },
    ["platform_dict.read"],
    // 真实空选项与有历史标签的场景分别返回。
    (path) => {
      if (path === "platform/dict-types") return groups;
      if (path === "platform/dict-items") return { total: 1, items: [item] };
      if (path === "platform/dict-options") return { total: 0, items: [] };
      if (path === "platform/dict-history") return item;
    },
  );
  await page.goto("/platform/dictionaries");
  await expect(page.getByText("旧标签", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "新增条目" })).toHaveCount(0);
  await page.getByRole("button", { name: "可用选项" }).click();
  await expect(page.getByText("暂无可用选项")).toBeVisible();
  await page.getByRole("button", { name: "历史回显" }).click();
  await page.getByLabel("历史值", { exact: true }).fill("old");
  await page.getByRole("button", { name: "查找标签" }).click();
  await expect(page.getByText("旧标签", { exact: true })).toBeVisible();
  expect(
    requests.some(
      // 分类编号 0 需要原样发往网关。
      (r) => r.url().includes("typeId=0"),
    ),
  ).toBe(true);
  expect(
    requests.some(
      // 历史回显按稳定编码和值查询。
      (r) => r.url().endsWith("dict-history?code=display&value=old"),
    ),
  ).toBe(true);
});

// 只提交登记键对应的字段，显式 false 不丢失。
test("系统参数按类型提交，生效查询独立读取", async ({ page }) => {
  const value = {
    id: "7",
    name: "紧凑显示",
    groupId: "0",
    groupEnabled: true,
    enabled: true,
    configKey: "display.compact",
    valueType: "boolean",
    booleanValue: true,
  };
  const calls = await businessGateway(
    page,
    { "/platform/parameters": "系统参数" },
    ["platform_config.read", "platform_config.write"],
    // 保存后列表仍返回原快照，另查生效值验证来源。
    (path, req) => {
      if (path === "platform/config-groups") return groups;
      if (path === "platform/configs") return { total: 1, items: [value] };
      if (path === "platform/effective-config") return { ...value, booleanValue: false };
      if (req.method() === "PUT") return { id: "7" };
    },
  );
  await page.goto("/platform/parameters");
  await page.getByRole("button", { name: "核对生效值" }).click();
  await expect(page.getByText("生效值 · 关闭")).toBeVisible();
  await page.getByRole("button", { name: "编辑参数" }).click();
  await page.getByLabel("参数值", { exact: true }).selectOption("false");
  await page.getByRole("button", { name: "保存", exact: true }).click();
  await expect
    .poll(
      // 不允许将编码、排序或其他类型的值混入修改请求。
      () =>
        calls
          .find(
            // 本场景仅有一次修改。
            (r) => r.method() === "PUT",
          )
          ?.postDataJSON(),
    )
    .toEqual({ name: "紧凑显示", groupId: "0", enabled: true, booleanValue: false });
});

const file = {
  id: "41",
  categoryId: "0",
  name: "readme.txt",
  mime: "text/plain",
  sha256: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
  status: "ready",
  size: 3,
  createdAt: 1762000000,
  verifiedAt: 1762000001,
};
const ticket = "s".repeat(54);
// 下载必须经过一次性签发与鉴权回读，不向浏览器暴露可直接访问的链接。
test("私有文件只接受当前文件的站内短时下载地址", async ({ page }) => {
  let attempt = 0;
  const calls = await businessGateway(
    page,
    { "/platform/files": "私有文件" },
    ["platform_file.read", "platform_file.download"],
    // 首次返回错位文件地址，二次返回正确的受限地址。
    (path) => {
      if (path === "platform/file-categories") return groups;
      if (path === "platform/files") return { items: [file], total: 1 };
      if (path === "platform/files/41") return file;
      if (path === "platform/files/41/link")
        return {
          url: `/api/v1/platform/files/${++attempt === 1 ? "42" : "41"}/content/${ticket}`,
          expiresAt: Math.floor(Date.now() / 1000) + 300,
        };
      if (path === `platform/files/41/content/${ticket}`) return { ...file, contentBase64: "YWJj" };
    },
  );
  await page.goto("/platform/files");
  await page.getByRole("button", { name: "readme.txt" }).click();
  await page.getByRole("button", { name: "下载原文" }).click();
  await expect(page.getByText(/下载地址无效/)).toBeVisible();
  expect(
    calls.some(
      // 文件编号不一致时不得发起回读。
      (r) => r.url().includes("/content/"),
    ),
  ).toBe(false);
  const pending = page.waitForEvent("download");
  await page.getByRole("button", { name: "下载原文" }).click();
  expect((await pending).suggestedFilename()).toBe("readme.txt");
  await expect(page.locator("a[href*='/content/']")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "删除文件" })).toHaveCount(0);
});

// 文件分类管理、下载和上传权限各自独立。
test("文件上传校验摘要并保留零值分类", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/platform/files": "私有文件" },
    ["platform_file.read", "platform_file.upload"],
    // 所有文件内容仅为浏览器内构造的三字节样本。
    (path, req) => {
      if (path === "platform/file-categories") return groups;
      if (path === "platform/files")
        return req.method() === "POST" ? file : { total: 0, items: [] };
    },
  );
  await page.goto("/platform/files");
  await page.getByRole("button", { name: "上传文件" }).click();
  await page
    .getByLabel("本地文件")
    .setInputFiles({ name: "readme.txt", mimeType: "text/plain", buffer: Buffer.from("abc") });
  await page.getByRole("button", { name: "确认上传" }).click();
  await expect
    .poll(
      // 摘要必须针对原始字节，不能散列 Base64 文本。
      () =>
        calls
          .find(
            // 捕获实际的上传正文。
            (r) => r.method() === "POST",
          )
          ?.postDataJSON(),
    )
    .toEqual({ categoryId: "0", name: "readme.txt", contentBase64: "YWJj", sha256: file.sha256 });
});
