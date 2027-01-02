import { type ReactNode, useRef } from "react";
import type { RhythmSegment } from "@/api/business/drafts";
import type { SegmentInput } from "./sequence";

// 只有可编辑的档位提供选段和调频动作，静态图没有交互入口。
interface ScoreControls {
  selected: number;
  choose: (index: number) => void;
  tune: (index: number, rate: string) => void;
}

// 一次手势只对应一个指针，频率相对按下位置变化，单击选段不修改已有值。
interface DragStart {
  pointer: number;
  y: number;
  rate: number;
  height: number;
}

// 鼠标、触控和键盘都按十分之一赫兹落在设备允许的区间。
function frequency(value: number) {
  return (Math.max(10, Math.min(80, Math.round(value * 10))) / 10).toFixed(1);
}

// 支持在柱面直接调整频率，同一条谱面只占用一个键盘制表位置。
function FrequencyBar({
  at,
  title,
  hz,
  length,
  invalid,
  controls,
  children,
}: {
  at: number;
  title: string;
  hz: number;
  length: number;
  invalid: boolean;
  controls: ScoreControls;
  children: ReactNode;
}) {
  const drag = useRef<DragStart | undefined>(undefined);
  const { selected, choose, tune } = controls;
  const active = selected === at;
  return (
    <button
      type="button"
      style={{ flexGrow: length }}
      title={`${title}，上下拖动调频`}
      aria-label={title}
      aria-pressed={active}
      aria-keyshortcuts="ArrowLeft ArrowRight ArrowDown ArrowUp"
      tabIndex={active ? 0 : -1}
      data-invalid={invalid}
      onClick={
        // 键盘回车和直接点选都不触发写入。
        () => choose(at)
      }
      onPointerDown={
        // 锁定起点和高度，不让调频过程中柱高变化影响手势。
        (event) => {
          if (!event.isPrimary || event.button !== 0 || event.currentTarget.matches(":disabled"))
            return;
          const button = event.currentTarget;
          button.setPointerCapture(event.pointerId);
          drag.current = {
            pointer: event.pointerId,
            y: event.clientY,
            rate: hz || 1,
            height: button.getBoundingClientRect().height,
          };
          choose(at);
        }
      }
      onPointerMove={
        // 忽略单击时的小幅抖动，按相对位移计算本次目标频率。
        (event) => {
          const start = drag.current;
          if (!start || start.pointer !== event.pointerId || !start.height) return;
          const dy = start.y - event.clientY;
          if (Math.abs(dy) < 3 && start.rate === hz) return;
          const value = frequency(start.rate + (dy * 8) / start.height);
          if (Number(value) !== hz) tune(at, value);
        }
      }
      onLostPointerCapture={
        // 正常抬起、系统取消手势或意外丢失捕获时都结束本次调节。
        () => {
          drag.current = undefined;
        }
      }
      onKeyDown={
        // 左右只切段，上下精调；不拦截浏览器组合快捷键。
        (event) => {
          if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
          const { key, currentTarget } = event;
          if (key === "ArrowLeft" || key === "ArrowRight") {
            event.preventDefault();
            const next =
              key === "ArrowLeft"
                ? currentTarget.previousElementSibling
                : currentTarget.nextElementSibling;
            if (next instanceof HTMLButtonElement) {
              choose(at + (key === "ArrowLeft" ? -1 : 1));
              next.focus({ preventScroll: true });
            }
          } else if (key === "ArrowUp" || key === "ArrowDown") {
            event.preventDefault();
            const value = frequency(hz + (key === "ArrowUp" ? 0.1 : -0.1));
            if (Number(value) !== hz) tune(at, value);
          }
        }
      }
    >
      {children}
    </button>
  );
}

// 静态概览和编辑面板使用同一坐标系，宽度代表分钟数，高度代表频率。
export function Score({
  segments,
  controls,
}: {
  segments: SegmentInput[];
  controls?: ScoreControls;
}) {
  return (
    <div className={controls ? "score score-live" : "score"}>
      {controls && (
        <div className="score-scale" aria-hidden="true">
          <span>8 Hz</span>
          <span>6</span>
          <span>4</span>
          <span>2</span>
          <span>0</span>
        </div>
      )}
      <div className="score-track">
        {segments.map(
          // 连续段号只用于定位，编辑过程不依赖预生成的协议数据。
          ({ rate, minutes }, i) => {
            const hz = Number(rate),
              length = Number(minutes);
            const invalid = !(hz >= 1 && hz <= 8 && length >= 1 && length <= 255);
            const style = { flexGrow: Math.max(1, Math.min(255, length || 0)) };
            const title = `第 ${i + 1} 段 · ${rate || "—"} Hz · ${minutes || "—"} 分钟`;
            const bar = (
              <span
                key="bar"
                className="score-bar"
                data-rate={invalid ? "—" : `${hz.toFixed(1)} Hz`}
                style={{ height: `${Math.max(2, Math.min(100, (hz || 0) * 12.5))}%` }}
              />
            );
            return controls ? (
              <FrequencyBar
                key={`position-${String(i + 1)}`}
                at={i}
                hz={hz}
                length={style.flexGrow}
                title={title}
                invalid={invalid}
                controls={controls}
              >
                {bar}
              </FrequencyBar>
            ) : (
              <span
                key={`position-${String(i + 1)}`}
                style={style}
                title={title}
                data-invalid={invalid}
              >
                {bar}
              </span>
            );
          },
        )}
      </div>
    </div>
  );
}

// 服务端以十分之一赫兹为单位，展示时始终保留一位小数。
export function editorSegments(segments: RhythmSegment[]) {
  return segments.map(
    // 编辑器保留尚未完成的输入。
    (s) => ({ rate: (s.rateTenths / 10).toFixed(1), minutes: String(s.durationMinutes) }),
  );
}
