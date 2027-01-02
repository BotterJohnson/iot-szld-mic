import { expect, it } from "vitest";
import { inspectCron } from "./cron";

// 数字五段式按后端闭区间、步长和周日规则解释。
it("预览日内时间且支持周日别名与单值起步", () => {
  const plan = inspectCron("5/15 7-12/2,21 1,15 * 0,7");
  expect(plan?.hours).toEqual([7, 9, 11, 21]);
  expect(plan?.minutes).toEqual([5, 20, 35, 50]);
  expect(plan?.weekdays).toEqual([0]);
  expect(plan?.either).toBe(true);
  expect(inspectCron("0 0 * * 1-5")?.either).toBe(false);
});
// 不把非法或不完整的表达式提交给网关。
it("拒绝越界、空列表、反向区间和不可能的日历", () => {
  for (const raw of [
    "*/0 * * * *",
    "0 24 * * *",
    "0 5-4 * * *",
    "1, 2 * * *",
    "0 0 31 2 *",
    "@hourly",
    "* * * * * *",
    "0 3 4 5 8",
  ])
    expect(inspectCron(raw)).toBeUndefined();
  expect(inspectCron("0 0 29 2 *")).toBeDefined();
  expect(inspectCron("0 0 31 2 1")).toBeDefined();
});
