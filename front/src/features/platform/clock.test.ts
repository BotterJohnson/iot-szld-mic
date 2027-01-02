import { expect, it } from "vitest";
import { beijingMillis } from "./clock";

// 审计和发布表单始终把本地日期控件解释为北京时间。
it("不依赖浏览器时区，保留零点和缺省值", () => {
  expect(beijingMillis("2026-01-01T08:00")).toBe(1767225600000);
  expect(beijingMillis("2026-01-01T00:00:01")).toBe(1767196801000);
  expect(beijingMillis("")).toBeUndefined();
});
