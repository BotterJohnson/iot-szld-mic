// 按编号末三位分配固定头像颜色，兼容超过浏览器安全整数范围的账号。
export function userTone(id: string) {
  return Math.abs(Number(id.slice(-3))) % 9;
}
