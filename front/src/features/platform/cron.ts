// 展开数字列表、通配、闭区间和正步长，日期通配语义与任务服务一致。
function parseField(raw: string | undefined, min: number, max: number) {
  if (!raw) return;
  const values = new Set<number>();
  let wildcard = false;
  for (const part of raw.split(",")) {
    const match = /^(\*|\d+)(?:-(\d+))?(?:\/(\d+))?$/.exec(part);
    if (!match) return;
    const [, left, right, stride] = match;
    const step = Number(stride ?? 1);
    const start = left === "*" ? min : Number(left);
    const end = right ? Number(right) : left === "*" || stride ? max : start;
    if (
      (left === "*" && right) ||
      start < min ||
      end > max ||
      end < start ||
      step < 1 ||
      step > max - min + 1
    )
      return;
    if (left === "*" && step === 1) wildcard = true;
    for (let n = start; n <= end; n += step) values.add(n);
  }
  return {
    wildcard,
    values: [...values].sort(
      // 数字顺序保持图上刻度从小到大。
      (a, b) => a - b,
    ),
  };
}

// 日内预览只表示配置允许的触发点，真实下一次运行由服务端按时区计算。
export function inspectCron(raw: string) {
  if (raw.length > 128) return;
  const fields = raw.split(" ");
  if (fields.length !== 5) return;
  const mins = parseField(fields[0], 0, 59),
    hours = parseField(fields[1], 0, 23);
  const days = parseField(fields[2], 1, 31),
    months = parseField(fields[3], 1, 12),
    week = parseField(fields[4], 0, 7);
  if (!mins || !hours || !days || !months || !week) return;
  const either = !week.wildcard && !days.wildcard;
  const possible = months.values.some(
    // 使用闰年的各月长度，避免错误拒绝 2 月 29 日。
    (month) =>
      days.values.some(
        // 日期和星期同时受限时还可由星期命中。
        (day) => day <= new Date(Date.UTC(2024, month, 0)).getUTCDate(),
      ),
  );
  if (!possible && !either) return;
  const weekdays = [
    ...new Set(
      week.values.map(
        // 0 和 7 都是周日。
        (day) => day % 7,
      ),
    ),
  ].sort();
  return { minutes: mins.values, hours: hours.values, weekdays, either };
}
