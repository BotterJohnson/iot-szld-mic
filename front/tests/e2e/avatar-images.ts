import type { Page } from "@playwright/test";

// 仅在测试进程内生成头像，绝不读取个人文件。
export const png = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
  "base64",
);
const origin = "http://127.0.0.1:5173";
const prefix = "https://avatar.invalid/mock.png?signature=";

// 对齐头像网关签发的五分钟链接，编号只用于区分不同版本。
export function avatarLink(version: string) {
  return {
    hasAvatar: true,
    avatarUrl: prefix + version,
    avatarExpiresAt: Math.floor(Date.now() / 1000) + 300,
  };
}

// 在安装网关前设置兜底，模拟图片读取不进入本机 Vite 或外部网络。
export async function avatarImages(page: Page) {
  const state = { requests: [] as string[], denied: [] as string[], broken: false };
  await page.route(
    "**/*",
    // 仅允许本机页面和静态资源，头像签名请求必须独立于应用鉴权。
    async (route) => {
      const request = route.request();
      const url = new URL(request.url());
      if (url.origin === origin && !url.pathname.startsWith("/api/") && request.method() === "GET")
        return route.continue();
      if (
        request.url().startsWith(prefix) &&
        request.method() === "GET" &&
        !(await request.headerValue("authorization")) &&
        !(await request.headerValue("cookie"))
      ) {
        state.requests.push(request.url());
        if (state.broken) return route.fulfill({ status: 403, body: "" });
        return route.fulfill({ contentType: "image/png", body: png });
      }
      state.denied.push(url.pathname);
      return route.abort();
    },
  );
  return state;
}
