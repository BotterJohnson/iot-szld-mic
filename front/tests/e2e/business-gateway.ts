import { expect, type Page, type Request } from "@playwright/test";

// 所有浏览器用例拦截真实网关，未声明的请求默认失败。
export async function businessGateway(
  page: Page,
  menus: Record<string, string>,
  permissions: string[],
  reply: (path: string, request: Request, url: URL) => object | undefined,
) {
  const requests: Request[] = [];
  await page.route(
    "/api/**",
    // 独立浏览器上下文中模拟当前账号和受控响应，任何写入都不透传。
    async (route) => {
      const request = route.request();
      const url = new URL(request.url());
      const path = url.pathname.replace("/api/v1/", "");
      const now = Math.floor(Date.now() / 1000);
      let data: object | undefined;
      if (path === "auth/restore")
        data = {
          accessToken: "test.business",
          accessExpiresAt: now + 900,
          sessionExpiresAt: now + 3600,
          profile: {
            userId: "100",
            username: "operator",
            displayName: "测试管理员",
            roles: ["operator"],
            permissions,
            menus: Object.entries(menus).map(
              // 依据用例提供的菜单构造稳定顺序。
              ([route, title], sortOrder) => ({
                route,
                title,
                sortOrder,
                code: `page${sortOrder}`,
                kind: "page",
                parentCode: "",
                icon: "",
              }),
            ),
          },
        };
      else {
        expect(request.headers().authorization).toBe("Bearer test.business");
        requests.push(request);
        data = reply(path, request, url);
      }
      if (!data) return route.abort();
      return route.fulfill({
        json: { code: 0, message: "成功", traceId: "0123456789abcdef0123456789abcdef", data },
      });
    },
  );
  return requests;
}
