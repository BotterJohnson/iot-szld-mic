import type { RhythmLevelPreview } from "@/api/business/drafts";

// 保留频率输入中的小数点和未完成的时长，防止切段时隐式取整。
export interface SegmentInput {
  rate: string;
  minutes: string;
}

// 重新排列时沿用分段对象，最终序号以显示顺序为准。
export function moveSegment(items: SegmentInput[], from: number, to: number) {
  const next = items.slice();
  next.splice(to, 0, ...next.splice(from, 1));
  return next;
}

// 预检和保存共用一份转换结果，网关需要 int32，越过业务范围仍可查看逐段提示。
export function packSequence(rate: string, items: SegmentInput[]): RhythmLevelPreview | undefined {
  if (!/^\d+$/.test(rate) || Number(rate) > 2147483647) return;
  const segments = [];
  for (const { rate: hz, minutes } of items) {
    if (!/^\d+(?:\.\d)?$/.test(hz) || !/^\d+$/.test(minutes)) return;
    const rateTenths = Math.round(Number(hz) * 10),
      durationMinutes = Number(minutes);
    if (rateTenths > 2147483647 || durationMinutes > 2147483647) return;
    segments.push({ position: segments.length + 1, rateTenths, durationMinutes });
  }
  return { staticRate: Number(rate), segments };
}
