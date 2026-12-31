import { useId } from "react";
import "./users-wave.css";

// 预览中 61 条主曲线的笔触宽度，按原顺序保留波峰的明暗起伏。
const weights = Array.from(
  { length: 61 },
  // 每五步推进一弧度，还原原稿线宽。
  (_, i) => 0.65 + 0.21 * Math.cos(i / 5),
);
// 按原稿两端的控制点插值，保持任意像素密度下的纤细线条。
const curves = weights.map(
  // 主波从左下向右上汇聚。
  (_, i) => {
    const t = i / 60;
    return `M-10 ${103 + 95 * t} C90 ${15 + 257 * t} 156 ${212 - 35 * t} 248 ${100 - 37 * t} S384 ${-18 + 130 * t} 450 ${-7 + 65 * t}`;
  },
);
const ripples = Array.from(
  { length: 34 },
  // 第二组波纹穿过主波并向右侧散开。
  (_, i) => `M58 ${170 + i * 2} Q220 ${5 + i * 2} 317 ${84 + i} T460 ${54 - i * 2}`,
);
// 共享矢量封面，渐变标识必须隔离各标签页上的独立实例。
export function UserWave() {
  const gradient = useId();
  return (
    <>
      <svg
        className="users-wave"
        aria-hidden="true"
        viewBox="0 0 411 149"
        preserveAspectRatio="none"
        fill="none"
      >
        <defs>
          <linearGradient id={gradient}>
            <stop stopColor="#87baff" stopOpacity=".08" />
            <stop offset=".38" stopColor="#459cea" stopOpacity=".56" />
            <stop offset=".82" stopColor="var(--wave-crest)" stopOpacity=".9" />
            <stop offset="1" stopColor="#4cc2e9" stopOpacity=".42" />
          </linearGradient>
        </defs>
        {curves.map(
          // 每条曲线单独渐变，保持交叠处的亮度。
          (d, i) => (
            <path
              key={d}
              d={d}
              stroke={`url(#${gradient})`}
              strokeOpacity={0.92 - i * 0.008}
              strokeWidth={weights[i]}
            />
          ),
        )}
        {ripples.map(
          // 辅波使用统一的细笔触。
          (d) => (
            <path d={d} key={d} stroke="#41b1e1" opacity=".26" strokeWidth=".6" />
          ),
        )}
      </svg>
      <span aria-hidden="true" className="users-glint" />
    </>
  );
}
