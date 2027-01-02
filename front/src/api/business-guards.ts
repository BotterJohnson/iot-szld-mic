import { validId } from "./id";
import { ApiError } from "./request";

// 只在 HTTP 响应边界接收未识别的数据。
type Guard<T> = (input: unknown) => input is T;

// 每一个响应字段都有对应的检查，新增字段时由类型检查提示补齐。
export function shape<T extends object>(guards: { [K in keyof T]-?: Guard<T[K]> }): Guard<T> {
  // 只读契约声明的键，忽略服务端向后兼容的新字段。
  return (input): input is T => {
    if (!input || typeof input !== "object" || Array.isArray(input)) return false;
    for (const name in guards) {
      if (!guards[name](Reflect.get(input, name))) return false;
    }
    return true;
  };
}

// 数组中的任何一条记录无效时整批拒收，避免误操作部分结果。
export function list<T>(guard: Guard<T>): Guard<T[]> {
  // 只接受响应中明确给出的数组。
  return (value): value is T[] => Array.isArray(value) && value.every(guard);
}

// 缺键与零值分别处理，不能用真假值判空。
export function optional<T>(guard: Guard<T>): Guard<T | undefined> {
  // 除缺失外，其余值仍按契约校验。
  return (value): value is T | undefined => value === undefined || guard(value);
}

// 业务编码不转成数字。
export function stringValue(input: unknown): input is string {
  return typeof input === "string";
}
// 不将字符串形式的开关视为已启用。
export function bool(input: unknown): input is boolean {
  return typeof input === "boolean";
}
// 时间戳、时长和分页总数不得丢失精度。
export function integer(input: unknown): input is number {
  return Number.isSafeInteger(input);
}
// 地理坐标允许有限小数。
export function decimal(input: unknown): input is number {
  return Number.isFinite(input);
}
// 设备和其他资源的路径主键均保留十进制文本，拒绝空白及路径片段。
export function target(value: string): string {
  if (!validId(value)) throw new ApiError("invalid", "所选记录的编号无效");
  return value;
}
// 文件回读只接受服务端签发的独立票据段，不跟随任意地址。
export function ticketPart(value: string): string {
  if (!/^[A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)*$/.test(value))
    throw new ApiError("invalid", "文件下载凭据无效");
  return value;
}
