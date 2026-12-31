import { expect, type Page } from "@playwright/test";

// 固定的 320 × 240 空白 PNG，仅作为隔离测试中的交互画布。
const image =
  "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAUAAAADwAQMAAABL4y8oAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAAAGUExURQAAAP///6XZn90AAAAJcEhZcwAADsMAAA7DAcdvqGQAAAAgSURBVGje7cGBAAAAAMOg+VMf4QJVAQAAAAAAAAAAwDcmcAABRdpoSAAAAABJRU5ErkJggg==";

// 拦截图形请求，按请求顺序分配模拟标识，绝不读取真实图像或发往真实服务。
export async function mockCaptcha(page: Page, purpose: "login" | "register") {
  const challenges: string[] = [];
  const previousIds: (string | null)[] = [];
  const control = { failImage: false };
  await page.route(
    "/api/v1/auth/captcha*",
    // 限制查询参数，避免误将表单凭据发往图片接口。
    async (route) => {
      const request = route.request();
      const query = new URL(request.url()).searchParams;
      expect(request.method()).toBe("GET");
      expect(query.get("purpose")).toBe(purpose);
      expect([...query.keys()].sort()).toEqual(
        query.has("previousId") ? ["previousId", "purpose"] : ["purpose"],
      );
      const challengeId = String(challenges.length + 1).padStart(32, "0");
      challenges.push(challengeId);
      previousIds.push(query.get("previousId"));
      const now = await page.evaluate(
        // 和浏览器的测试时钟保持一致，快进后新签发的图形仍有完整有效期。
        () => Date.now(),
      );
      await route.fulfill({
        json: {
          code: 0,
          message: "OK",
          data: {
            challengeId,
            image: control.failImage ? "data:image/png;base64,AAAA" : image,
            expiresAt: Math.floor(now / 1000) + 120,
          },
          traceId: "1234567890abcdef1234567890abcdef",
        },
      });
    },
  );
  return { challenges, previousIds, control };
}

// 空白夹具只测试交互，取三个固定的非边界像素，按实际显示宽高进行缩放。
export async function selectMockPoints(page: Page, touch = false) {
  const img = page.getByRole("dialog").getByAltText("图形验证");
  await expect(img).toHaveAttribute("src", image);
  await img.waitFor();
  await img.scrollIntoViewIfNeeded();
  const bounds = await img.boundingBox();
  if (!bounds) throw new Error("未渲染测试画布");
  for (const [x, y] of [
    [43, 98],
    [147, 208],
    [271, 129],
  ] as const) {
    const left = bounds.x + (bounds.width * x) / 320;
    const top = bounds.y + (bounds.height * y) / 240;
    if (touch) await page.touchscreen.tap(left, top);
    else await page.mouse.click(left, top);
  }
}
