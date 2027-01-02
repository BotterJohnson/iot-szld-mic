import { describe, expect, it } from "vitest";
import { moveSegment, packSequence } from "./sequence";

const a = { rate: "5.2", minutes: "6" },
  b = { rate: "1.0", minutes: "255" };
// 核验编辑单位、换序和离散频率边界。
describe("律动分段", () => {
  // 换序不改变原数据，序号在提交前重新连续分配。
  it("将段宽、频率正确写入整数协议字段", () => {
    const items = [a, b];
    expect(packSequence("5", moveSegment(items, 1, 0))).toEqual({
      staticRate: 5,
      segments: [
        { position: 1, rateTenths: 10, durationMinutes: 255 },
        { position: 2, rateTenths: 52, durationMinutes: 6 },
      ],
    });
    expect(items[0]).toBe(a);
  });
  // 输入中间态不可冒充有效参数，超界整数由服务端给出逐段原因。
  it("阻止把空值或多余小数位静默变成合法数值", () => {
    for (const rate of ["", "5.24", "x", "6e0"])
      expect(packSequence("2", [{ rate, minutes: "3" }])).toBeUndefined();
    expect(packSequence("4.5", [a])).toBeUndefined();
    expect(packSequence("4", [{ rate: "3", minutes: "1.1" }])).toBeUndefined();
    expect(packSequence("4", [{ rate: "9", minutes: "0" }])?.segments[0]).toEqual({
      position: 1,
      rateTenths: 90,
      durationMinutes: 0,
    });
  });
});
