import { ArrowLeft, ArrowRight, AudioLines, Copy, Plus, Trash2 } from "lucide-react";
import { useLayoutEffect, useRef, useState } from "react";
import { previewRhythmLevel, type RhythmLevelView, saveRhythmLevel } from "@/api/business/drafts";
import { field, useRead } from "../shared/data";
import { Button, Editor, Entry, InputError, Loading, Notice } from "../shared/ui";
import { editorSegments, Score } from "./score";
import { moveSegment, packSequence, type SegmentInput } from "./sequence";

const reasons: Record<string, string> = {
  positive_required: "静态频率应为正整数",
  count_1_to_64: "需保留 1 至 64 段",
  not_contiguous: "段号应连续",
  range_10_to_80: "频率范围为 1.0 至 8.0 Hz",
  range_1_to_255: "时长范围为 1 至 255 分钟",
};

// 仅在当前分段快照通过预检后允许提交，任何改变都会使旧预检失效。
export function LevelEditor({
  id,
  modeId,
  level,
  close,
}: {
  id: string;
  modeId: string;
  level?: RhythmLevelView;
  close: () => void;
}) {
  const [parts, setParts] = useState<SegmentInput[]>(
    level?.segments.length ? editorSegments(level.segments) : [{ rate: "4.0", minutes: "1" }],
  );
  const [rate, setRate] = useState(String(level?.staticRate ?? ""));
  const [index, select] = useState(0);
  const strip = useRef<HTMLDivElement>(null);
  const feedback = useRef<HTMLDivElement>(null);
  const rateField = useRef<HTMLInputElement>(null);
  const minutesField = useRef<HTMLInputElement>(null);
  const staticField = useRef<HTMLInputElement>(null);
  // 只在分段条内部移动焦点，避免长达 64 段时需反复按制表键。
  function focusIndex(next: number) {
    const button = strip.current?.children.item(next);
    if (!(button instanceof HTMLButtonElement)) return;
    select(next);
    button.focus({ preventScroll: true });
  }
  // 从网关返回的一基序号跳到对应输入框，不以处方号或主键推算位置。
  function focusIssue(position: number, field: string) {
    if (position > 0 && position <= parts.length) select(position - 1);
    const input =
      field === "staticRate"
        ? staticField.current
        : field === "durationMinutes"
          ? minutesField.current
          : rateField.current;
    input?.focus({ preventScroll: true });
    input?.scrollIntoView({ block: "center" });
  }
  useLayoutEffect(
    // 仅滚动段号条，拖动调频和切换选段均不改变整个抽屉的阅读位置。
    () => {
      const row = strip.current;
      const button = row?.children.item(index);
      if (!row || !(button instanceof HTMLElement)) return;
      const offset = button.offsetLeft;
      const end = offset + button.offsetWidth;
      if (offset < row.scrollLeft + 3) row.scrollLeft = offset - 3;
      else if (end > row.scrollLeft + row.clientWidth - 3)
        row.scrollLeft = end - row.clientWidth + 3;
    },
    [index],
  );
  const [dirty, mark] = useState(false);
  const [check, request] = useState(0);
  const packed = packSequence(rate, parts);
  const preview = useRead(
    ["rhythm", "preview", id, modeId, check, packed],
    // 预检为无副作用的查询，换段编辑后取消旧结果。
    (signal) =>
      packed ? previewRhythmLevel(packed, signal) : Promise.reject(new InputError("请补全分段")),
    check > 0 && !!packed,
  );
  const result = check > 0 ? preview.data : undefined;
  const part = parts[index] ?? { rate: "", minutes: "" };
  const total = parts.reduce(
    // 仅累计完整的分钟值，预检会再核对。
    (sum, item) => sum + (Number(item.minutes) || 0),
    0,
  );
  useLayoutEffect(
    // 预检反馈位于抽屉底部，失败时将第一条问题带入可见区。
    () => {
      if (
        check > 0 &&
        (preview.error || (result && (!result.valid || result.totalMinutes !== total)))
      ) {
        feedback.current?.scrollIntoView({ block: "start" });
      }
    },
    [check, preview.error, result, total],
  );
  const start = parts.slice(0, index).reduce(
    // 沿时间轴累计前序时长，输入未完成时暂不显示起止分钟。
    (sum, item) => sum + Number(item.minutes),
    0,
  );
  const timed = parts.every(
    // 非法时长不能用于显示确定的时间范围。
    (item) =>
      /^\d+$/.test(item.minutes) && Number(item.minutes) >= 1 && Number(item.minutes) <= 255,
  );
  // 保持前移或后移后的焦点落在原选中段。
  function update(next: SegmentInput[], at = index) {
    mark(true);
    request(0);
    setParts(next);
    select(at);
  }
  // 单段录入和滑杆共用更新逻辑。
  function change(patch: Partial<SegmentInput>, at = index) {
    const source = parts[at];
    if (!source) return;
    const next = parts.slice();
    next[at] = { ...source, ...patch };
    update(next, at);
  }
  // 复制或插入均紧邻当前段，避免长序列追加后找不到编辑位置。
  function insert(value: SegmentInput) {
    const next = parts.slice();
    next.splice(index + 1, 0, value);
    update(next, index + 1);
  }
  return (
    <Editor
      title={level ? "编辑档位" : "新增档位"}
      onClose={close}
      refresh="rhythm"
      submit="保存档位"
      secondary={
        result?.valid && result.totalMinutes === total && !preview.isFetching ? (
          <span className="rh-approved" role="status">
            预检通过<span> · {total} 分钟</span>
          </span>
        ) : (
          <Button
            onClick={
              // 每次主动预检使用独立查询标识，编辑后旧结果立即失效。
              () => request(Date.now())
            }
            disabled={!packed}
            busy={preview.isFetching}
          >
            预检分段
          </Button>
        )
      }
      disabled={!result?.valid || preview.isFetching || result.totalMinutes !== total}
      dirty={dirty || undefined}
      onSave={
        // 只写入预检通过的整数表示，保持协议精度。
        async (data) => {
          if (!packed || !result?.valid || result.totalMinutes !== total)
            throw new InputError("请重新预检分段");
          await saveRhythmLevel({
            id,
            modeId,
            levelId: level?.id,
            code: field(data, "code"),
            name: field(data, "name"),
            nameEn: field(data, "nameEn"),
            sortOrder: Number(field(data, "sortOrder")),
            ...packed,
          });
        }
      }
    >
      <div className="rh-pair biz-wide">
        <Entry label="中文名" name="name" required maxLength={128} defaultValue={level?.name} />
        <Entry label="编码" name="code" required maxLength={64} defaultValue={level?.code} />
      </div>
      <div className="rh-studio biz-section">
        <div className="biz-row">
          <div className="id-row">
            <AudioLines size={18} />
            <strong>分段频率</strong>
            <span className="biz-caption">{parts.length} / 64 段</span>
          </div>
          <b>{timed ? `共 ${total} 分钟` : "请检查时长"}</b>
        </div>
        <Score
          segments={parts}
          controls={{
            selected: index,
            choose: select,
            // 手势更新指定段，不依赖异步更新的选中索引。
            tune: (at, value) => change({ rate: value }, at),
          }}
        />
        <div className="biz-row biz-caption">
          <span>0 分钟</span>
          <strong aria-live="polite">
            第 {index + 1} 段{timed && ` · ${start}–${start + Number(part.minutes)} 分钟`}
          </strong>
          <span>{timed ? total : "—"} 分钟</span>
        </div>
        <div className="rh-indices" ref={strip}>
          {parts.map(
            // 等宽编号提供键盘可达的第二个分段入口。
            (s, i) => (
              <button
                type="button"
                aria-pressed={index === i}
                key={`position-${String(i + 1)}`}
                aria-label={`选中段号 ${i + 1}`}
                aria-keyshortcuts="ArrowLeft ArrowRight Home End"
                tabIndex={index === i ? 0 : -1}
                onKeyDown={
                  // 支持单步移动和首尾跳转，切换选段不修改分段数据。
                  (event) => {
                    if (event.ctrlKey || event.altKey || event.shiftKey || event.metaKey) return;
                    const targets: Record<string, number> = {
                      ArrowLeft: i - 1,
                      ArrowRight: i + 1,
                      Home: 0,
                      End: parts.length - 1,
                    };
                    const next = targets[event.key];
                    if (next === undefined) return;
                    event.preventDefault();
                    if (next >= 0 && next < parts.length) focusIndex(next);
                  }
                }
                title={`${s.rate} Hz · ${s.minutes} 分钟`}
                onClick={
                  // 只切换选中段，不影响已有预检。
                  () => select(i)
                }
              >
                {String(i + 1).padStart(2, "0")}
              </button>
            ),
          )}
        </div>
        <div className="rh-knobs">
          <div>
            <Entry
              label="频率（Hz）"
              ref={rateField}
              type="number"
              step="0.1"
              min={1}
              max={8}
              required
              value={part.rate}
              onChange={
                // 保留数值输入的小数位。
                (e) => change({ rate: e.target.value })
              }
            />
            <input
              aria-label="调整频率"
              type="range"
              min={1}
              max={8}
              step="0.1"
              value={part.rate || 1}
              onChange={
                // 键盘方向键单次增减十分之一赫兹。
                (e) => change({ rate: e.target.value })
              }
            />
            <div className="biz-row biz-caption">
              <span>1.0 Hz</span>
              <span>8.0 Hz</span>
            </div>
          </div>
          <div>
            <Entry
              label="时长（分钟）"
              ref={minutesField}
              type="number"
              min={1}
              max={255}
              required
              value={part.minutes}
              onChange={
                // 输入分钟后立即联动分段宽度。
                (e) => change({ minutes: e.target.value })
              }
            />
            <input
              aria-label="调整时长"
              type="range"
              min={1}
              max={255}
              value={part.minutes || 1}
              onChange={
                // 滑杆的分钟值为整数。
                (e) => change({ minutes: e.target.value })
              }
            />
            <div className="biz-row biz-caption">
              <span>1 分钟</span>
              <span>255 分钟</span>
            </div>
          </div>
        </div>
        <div className="biz-row rh-operations">
          <Button
            disabled={index === 0}
            onClick={
              // 交换相邻段并跟随选中位置。
              () => update(moveSegment(parts, index, index - 1), index - 1)
            }
          >
            <ArrowLeft />
            前移
          </Button>
          <Button
            disabled={index + 1 === parts.length}
            onClick={
              // 末段不再向后交换。
              () => update(moveSegment(parts, index, index + 1), index + 1)
            }
          >
            后移
            <ArrowRight />
          </Button>
          <Button
            disabled={parts.length >= 64}
            onClick={
              // 复制当前段的两个原始输入值。
              () => insert({ ...part })
            }
          >
            <Copy />
            复制
          </Button>
          <Button
            disabled={parts.length >= 64}
            onClick={
              // 新段从一分钟开始，频率衔接当前段。
              () => insert({ rate: part.rate, minutes: "1" })
            }
          >
            <Plus />
            插入
          </Button>
          <Button
            aria-label="删除当前段"
            title="删除当前段"
            disabled={parts.length <= 1}
            onClick={
              // 删除后选择相邻有效段号。
              () => {
                const next = parts.slice();
                next.splice(index, 1);
                update(next, Math.min(index, next.length - 1));
              }
            }
          >
            <Trash2 />
          </Button>
        </div>
      </div>
      <div className="rh-pair">
        <Entry label="英文名" name="nameEn" maxLength={160} defaultValue={level?.nameEn} />
        <Entry
          label="顺序"
          name="sortOrder"
          type="number"
          min={-2147483648}
          max={2147483647}
          required
          defaultValue={level?.sortOrder ?? 0}
        />
      </div>
      <div className="biz-row">
        <Entry
          label="静态频率原值"
          ref={staticField}
          type="number"
          required
          min={1}
          max={2147483647}
          value={rate}
          onChange={
            // 静态值同样属于预检输入。
            (e) => {
              request(0);
              setRate(e.target.value);
            }
          }
        />
        <p className="biz-caption">上下拖动图中的柱条调频，也可用 ← → 切段、↑ ↓ 微调。</p>
      </div>
      {!packed && (
        <p className="biz-caption">
          补全静态频率和各段时长后可预检。频率最多一位小数，分钟为整数。
        </p>
      )}
      {check > 0 && (!result?.valid || result.totalMinutes !== total) && (
        <div ref={feedback}>
          <Loading query={preview} />
          {result?.valid && result.totalMinutes !== total && (
            <Notice tone="warning">服务端时长不一致，请重新检查</Notice>
          )}
          {result && !result.valid && (
            <Notice tone="warning">
              预检未通过
              {result.issues.map(
                // 按网关返回的输入序号定位问题。
                (item) => (
                  <Button
                    variant="link"
                    key={item.index + item.field}
                    onClick={
                      // 校验问题只能定位字段，不会派发保存操作。
                      () => focusIssue(item.index, item.field)
                    }
                  >
                    {item.index ? `第 ${item.index} 段 · ` : ""}
                    {reasons[item.reason] ?? item.reason}
                  </Button>
                ),
              )}
            </Notice>
          )}
        </div>
      )}
    </Editor>
  );
}
