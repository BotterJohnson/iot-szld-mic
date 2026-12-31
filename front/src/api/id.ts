// 限定有符号 64 位编号，不让浏览器的浮点精度改变查询目标。
export function validId(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^(?:0|-?[1-9]\d{0,18})$/.test(value) &&
    BigInt(value) >= -9223372036854775808n &&
    BigInt(value) <= 9223372036854775807n
  );
}
