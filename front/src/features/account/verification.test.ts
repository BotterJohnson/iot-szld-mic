import { expect, it } from "vitest";
import { logicalPoint } from "./verification";

// 图片按 CSS 像素缩放，点选和提示带边界仍以整张逻辑图为准。
it("整图坐标兼容半宽显示，排除提示带和图片外部", () => {
  const rect = { left: 20, top: 40, width: 160, height: 120 };
  expect(logicalPoint(rect, 20, 69.9)).toBeNull();
  expect(logicalPoint(rect, 20, 70)).toEqual({ x: 0, y: 60 });
  expect(logicalPoint(rect, 179.99, 159.99)).toEqual({ x: 319, y: 239 });
  expect(logicalPoint(rect, 180, 160)).toBeNull();
  expect(logicalPoint(rect, 19, 100)).toBeNull();
});
