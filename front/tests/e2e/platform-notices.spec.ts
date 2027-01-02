import { expect, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const item = { id: "-2", title: "维护通知", content: "第一行\n<b>只显示文本</b>" };

// 消息查看只读，点击标记后才登记阅读。
test("消息阅读独立授权，切到未读筛选不自动提交", async ({ page }) => {
  let read = false;
  const calls = await businessGateway(
    page,
    { "/platform/inbox": "消息中心" },
    ["platform_inbox.read", "platform_inbox.mark"],
    // 未读条目在明确登记后移出未读集合。
    (path, req, url) => {
      if (path === "platform/inbox")
        return {
          total: read ? 0 : 1,
          unread: read ? 0 : 1,
          items: read && url.searchParams.get("unreadOnly") === "true" ? [] : [item],
        };
      if (path === "platform/inbox/-2/read" && req.method() === "POST") {
        read = true;
        return { id: "-2", readAtMs: 1767225600000, created: true };
      }
    },
  );
  await page.goto("/platform/inbox");
  await page.getByRole("button", { name: /只看未读/ }).click();
  await expect(page.getByText(/<b>只显示文本<\/b>/)).toBeVisible();
  expect(
    calls.every(
      // 列表和预览均不产生阅读登记。
      (r) => r.method() === "GET",
    ),
  ).toBe(true);
  await page.getByRole("button", { name: "标为已读" }).click();
  await expect(page.getByText("没有未读消息")).toBeVisible();
  expect(
    calls
      .filter(
        // 首次阅读仅发送一个空对象。
        (r) => r.method() === "POST",
      )
      .map(
        // 不能从正文覆盖用户或入口。
        (r) => r.postDataJSON(),
      ),
  ).toEqual([{}]);
});

// 草稿内容以纯文本展示，预约时间按北京时间提交。
test("公告预约发布校验生效窗口和受众", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/platform/notices": "公告管理" },
    ["platform_notice.read", "platform_notice.publish"],
    // 发布权限不含文案维护权限。
    (path) => {
      if (path === "platform/notices")
        return { items: [{ ...item, status: "draft", audience: "all", readCount: 0 }], total: 1 };
      if (path.endsWith("publish")) return { id: item.id, status: "published" };
    },
  );
  await page.goto("/platform/notices");
  await expect(page.getByRole("button", { name: "新增公告" })).toHaveCount(0);
  await page.getByRole("button", { name: "发布公告" }).click();
  await page.getByLabel("生效时间").fill("2099-01-03T10:00");
  await page.getByLabel("截止时间").fill("2099-01-01T10:00");
  await expect(page.getByRole("button", { name: "确认发布" })).toBeDisabled();
  await page.getByLabel("截止时间").fill("2099-01-04T10:00");
  await page.getByRole("button", { name: "确认发布" }).click();
  await expect
    .poll(
      // 核验发到网关的时间边界。
      () =>
        calls
          .find(
            // 忽略列表重新读取。
            (r) => r.method() === "POST",
          )
          ?.postDataJSON(),
    )
    .toEqual({
      publishedAtMs: Date.parse("2099-01-03T10:00+08:00"),
      expiresAtMs: Date.parse("2099-01-04T10:00+08:00"),
    });
});

// 编辑时同步预览多行文字，草稿保存不隐式发布。
test("草稿实时预览纯文本并保持独立保存", async ({ page }) => {
  const calls = await businessGateway(
    page,
    { "/platform/notices": "公告管理" },
    ["platform_notice.read", "platform_notice.write"],
    // 受众只写入明确选择的入口。
    (path, req) =>
      path === "platform/notices"
        ? req.method() === "POST"
          ? { id: "0", status: "draft" }
          : { items: [], total: 0 }
        : undefined,
  );
  await page.goto("/platform/notices");
  await page.getByRole("button", { name: "新增公告" }).click();
  await page.getByLabel("标题", { exact: true }).fill(item.title);
  await page.getByLabel("正文", { exact: true }).fill(item.content);
  await page.getByLabel("受众", { exact: true }).selectOption("mini");
  await expect(page.getByRole("article").getByText(/<b>只显示文本<\/b>/)).toBeVisible();
  await page.getByRole("button", { name: "保存草稿" }).click();
  await expect
    .poll(
      // 检查正文换行与尖括号原样提交。
      () =>
        calls
          .filter(
            // 不能自动进入发布动作。
            (r) => r.method() === "POST",
          )
          .map(
            // 只核对草稿契约字段。
            (r) => r.postDataJSON(),
          ),
    )
    .toEqual([{ title: item.title, content: item.content, audience: "mini" }]);
});
