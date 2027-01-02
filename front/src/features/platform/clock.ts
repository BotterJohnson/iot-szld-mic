// 日期控件提供不含时区的文本，按北京时间转换；留空时省略筛选或发布边界。
export function beijingMillis(value: string) {
  return value ? Date.parse(`${value}+08:00`) : undefined;
}
