import { QueryClient, QueryClientProvider, QueryObserver } from "@tanstack/react-query";
import { renderToStaticMarkup } from "react-dom/server";
import { expect, it, vi } from "vitest";
import { session } from "@/api/session";
import { WorkspacePane } from "@/components/common/workspace-layer";
import { AvatarEditor, SelfAvatar } from "./avatar";

// 只读详情和侧栏均应回退到首个完整字符，不暴露上传和移除入口。
it("未提供头像时保留姓名首字，未授权不展示管理按钮", () => {
  const html = renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <SelfAvatar name="李四" />
      <AvatarEditor
        target={{ kind: "user", client: "mini", userId: "12" }}
        name="张三"
        editable={false}
      />
    </QueryClientProvider>,
  );
  expect(html).toContain(">李<");
  expect(html).toContain(">张<");
  expect(html).not.toMatch(/管理头像|type="file"|<img/);
});

// 只有可编辑详情提供管理入口，触发器不能提交外层资料表单。
it("已授权用户可独立打开头像管理", () => {
  const html = renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <AvatarEditor target={{ kind: "user", client: "web", userId: "12" }} name="张三" editable />
    </QueryClientProvider>,
  );
  expect(html).toContain('aria-label="管理头像"');
  expect(html).toContain('type="button"');
});

// 用渲染时登记的真实查询模拟保留页，头像失效时只更新仍在前台的头像。
it.each([false, true])(
  "按页面激活状态重读头像，缓存与侧栏头像仍可用（active=%s）",
  async (active) => {
    const client = new QueryClient();
    const now = Math.floor(Date.now() / 1000);
    const picture = {
      hasAvatar: true,
      avatarUrl: "https://images.invalid/icon?key=sample&version=1",
      avatarExpiresAt: now + 300,
    };
    const http = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        Response.json({
          code: 0,
          message: "成功",
          traceId: "",
          data: {
            accessToken: "test.avatar",
            accessExpiresAt: now + 300,
            sessionExpiresAt: now + 600,
            profile: {
              userId: "7",
              username: "qa",
              displayName: "测试",
              roles: [],
              menus: [],
              permissions: ["account.view", "user.read"],
            },
          },
        }),
      )
      // 每次都返回新响应，保证头像读取走完整请求和解析流程。
      .mockImplementation(async () =>
        Response.json({ code: 0, message: "成功", traceId: "", data: picture }),
      );
    vi.useFakeTimers();
    vi.stubGlobal("fetch", http);
    try {
      await session.restore();
      http.mockClear();
      // 侧栏不属于任何页面，另一个用户的详情随标签切到后台。
      function render() {
        return renderToStaticMarkup(
          <QueryClientProvider client={client}>
            <SelfAvatar name="测试" />
            <WorkspacePane route="/identity/users" active={active}>
              <AvatarEditor
                target={{ kind: "user", client: "web", userId: "12" }}
                name="张三"
                editable
              />
            </WorkspacePane>
          </QueryClientProvider>,
        );
      }
      render();
      // 静态渲染不会订阅查询，使用同一份配置补上观察者，模拟已加载头像。
      const subscriptions = client
        .getQueryCache()
        .getAll()
        .map(
          // 通过公开查询接口触发正常的激活与失效行为。
          (query) => {
            client.setQueryData(query.queryKey, picture);
            const observer = new QueryObserver(client, {
              ...query.options,
              queryKey: query.queryKey,
            });
            return observer.subscribe(
              // 读请求通过 Fetch 边界断言，不依赖回调次数。
              () => undefined,
            );
          },
        );
      await client.invalidateQueries();
      const paths = http.mock.calls.map(
        // 只核对公开契约路径。
        ([url]) => url,
      );
      expect(paths).toHaveLength(active ? 2 : 1);
      expect(paths).toContain("/api/v1/account/avatar");
      if (active) expect(paths).toContain("/api/v1/identity/users/12/avatar?client=web");
      const html = render();
      expect(html.match(/<img/g)).toHaveLength(2);
      expect(html.match(/<img[^>]*referrerPolicy="no-referrer"/g)).toHaveLength(2);
      expect(
        html.match(/<img[^>]*src="https:\/\/images.invalid\/icon\?key=sample&amp;version=1"/g),
      ).toHaveLength(2);
      expect(html).not.toContain("test.avatar");
      // 重新签发失败不能继续在活动入口展示未重新授权的旧地址。
      http.mockImplementation(
        // 使用测试网关返回签名服务暂不可用。
        async () =>
          Response.json(
            { code: 503, message: "暂不可用", traceId: "", data: null },
            { status: 503 },
          ),
      );
      await client.invalidateQueries();
      const failed = render();
      expect(failed).toContain(">测<");
      expect(failed.match(/<img/g) ?? []).toHaveLength(active ? 0 : 1);
      for (const release of subscriptions) release();
    } finally {
      client.clear();
      vi.useRealTimers();
      vi.unstubAllGlobals();
    }
  },
);
