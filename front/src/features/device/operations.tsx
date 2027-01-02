import {
  Activity,
  ArrowLeft,
  ArrowRight,
  Clock3,
  Play,
  SlidersHorizontal,
  Square,
} from "lucide-react";
import { useState } from "react";
import { getFleetCapabilities } from "@/api/business/fleet";
import * as api from "@/api/business/ops";
import {
  duration,
  field,
  rejectedBeforeDispatch,
  time,
  useAccess,
  useFilter,
  useRead,
} from "../shared/data";
import {
  Badge,
  Button,
  Drawer,
  Editor,
  Entry,
  Line,
  Loading,
  Notice,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
} from "../shared/ui";
import "./operations.css";

const states: Record<string, string> = {
  online: "在线",
  offline: "离线",
  unknown: "未知",
  using: "使用中",
  completed: "已结束",
  unresolved: "待核实",
  active: "进行中",
  running: "使用中",
};
const hour = 3600000;

// 使用证据和心跳证据分开查询，字段权限不足时不影响另一项。
export function Timeline({
  id,
  close,
  onCommands,
}: {
  id: string;
  close: () => void;
  onCommands?: () => void;
}) {
  const [view, setView] = useState("beats");
  return (
    <Drawer title="运维时间线" description={`设备 #${id}`} onClose={close}>
      <div className="id-stack biz-wide">
        <div className="biz-row">
          <Switcher
            label="记录类型"
            value={view}
            items={[
              ["beats", "心跳与连接"],
              ["usage", "使用时段"],
            ]}
            onChange={setView}
          />
          {onCommands && (
            <Button onClick={onCommands}>
              指令与应答
              <ArrowRight />
            </Button>
          )}
        </div>
        {view === "beats" ? <Heartbeats id={id} /> : <Usage id={id} />}
      </div>
    </Drawer>
  );
}

// 支持逐段聚焦核对连接变化，空档使用后端标记的未知状态。
function Heartbeats({ id }: { id: string }) {
  const [end, setEnd] = useState(Date.now);
  const [hours, setHours] = useState("24");
  const [selected, setSelected] = useState<number>();
  const [shown, setShown] = useState(30);
  const span = Number(hours) * hour;
  const from = end - span;
  const query = useRead(
    ["devices", "timeline", id, from, end],
    // 起止均为毫秒，单次不超过 31 天。
    (signal) => api.getDeviceTimeline({ id, fromMs: from, toMs: end }, signal),
  );
  const periods = query.data?.periods ?? [];
  const samples = query.data?.samples ?? [];
  const current = (selected === undefined ? undefined : periods[selected]) ?? periods.at(-1);
  const totals: Record<string, number> = { online: 0, offline: 0, unknown: 0 };
  for (const period of periods)
    totals[period.state] = (totals[period.state] ?? 0) + period.toMs - period.fromMs;
  // 改变窗口后清空原区间的选中索引。
  function move(value: number) {
    setEnd(Math.min(Date.now(), value));
    setSelected(undefined);
    setShown(30);
  }
  return (
    <div className="id-stack">
      <div className="biz-row">
        <Switcher
          label="时间跨度"
          value={hours}
          items={[
            ["1", "1 小时"],
            ["24", "24 小时"],
            ["168", "7 天"],
            ["720", "30 天"],
          ]}
          onChange={
            // 以当前右边界缩放窗口。
            (next) => {
              setHours(next);
              move(end);
            }
          }
        />
        <div className="id-row">
          <Button
            aria-label="上一时间段"
            onClick={
              // 查询前一个完整窗口。
              () => move(end - span)
            }
          >
            <ArrowLeft />
          </Button>
          <Button
            onClick={
              // 显式刷新至当前时间。
              () => move(Date.now())
            }
          >
            现在
          </Button>
          <Button
            aria-label="下一时间段"
            disabled={end >= Date.now() - 1000}
            onClick={
              // 不查询未来数据。
              () => move(end + span)
            }
          >
            <ArrowRight />
          </Button>
        </div>
      </div>
      <Loading query={query} />
      {query.data && (
        <>
          <section className="ops-window biz-section">
            <div className="biz-row">
              <h3>
                <Activity size={16} /> 连接时间轴
              </h3>
              <small>{samples.length} 个心跳样本</small>
            </div>
            <fieldset
              className="ops-strip"
              aria-label="连接区间"
              title="选择时段查看起止时间，左右键逐段切换"
            >
              {periods.map(
                // 实际时长决定条宽，键盘可逐段查看极短区间。
                (period, index) => (
                  <button
                    key={period.fromMs}
                    type="button"
                    data-state={period.state}
                    style={{ flexGrow: Math.max(0, period.toMs - period.fromMs) }}
                    aria-pressed={current === period}
                    aria-label={`第 ${index + 1} 段 · ${states[period.state] ?? "未知"}`}
                    aria-keyshortcuts="ArrowLeft ArrowRight Home End"
                    tabIndex={current === period ? 0 : -1}
                    onKeyDown={
                      // 一个时间窗只占一个制表位置，方向键仍能逐段查看极短区间。
                      (event) => {
                        if (event.shiftKey || event.ctrlKey || event.metaKey || event.altKey)
                          return;
                        const { key, currentTarget: button } = event;
                        let to: Element | null | undefined;
                        if (key === "ArrowLeft") to = button.previousElementSibling;
                        else if (key === "ArrowRight") to = button.nextElementSibling;
                        else if (key === "Home") to = button.parentElement?.firstElementChild;
                        else if (key === "End") to = button.parentElement?.lastElementChild;
                        else return;
                        event.preventDefault();
                        if (to instanceof HTMLButtonElement) to.focus({ preventScroll: true });
                      }
                    }
                    onClick={
                      // 点击锁定该时段的起止证据。
                      () => setSelected(index)
                    }
                    onFocus={
                      // 键盘和触控读取同一份证据。
                      () => setSelected(index)
                    }
                  />
                ),
              )}
            </fieldset>
            <div className="biz-row biz-caption">
              <span>{time(from)}</span>
              <span>{time(end)}</span>
            </div>
            <div className="ops-stat-grid">
              {Object.entries(totals).map(
                // 只统计接口返回的实际区间。
                ([state, ms]) => (
                  <div data-state={state} key={state}>
                    <small>{states[state]}</small>
                    <b>{duration(ms)}</b>
                  </div>
                ),
              )}
            </div>
            {current ? (
              <div className="ops-evidence" role="status">
                {states[current.state]} · {time(current.fromMs)} — {time(current.toMs)}
              </div>
            ) : (
              <span>未返回可核对的区间</span>
            )}
          </section>
          <div className="biz-row">
            <h3>心跳采样</h3>
            <span className="biz-caption">间隔按上一次实际心跳计算</span>
          </div>
          {samples.length ? (
            <ol className="biz-story">
              {samples
                .slice(-shown)
                .reverse()
                .map(
                  // 最新优先，首包缺少实际间隔时不填零。
                  (sample, index) => {
                    const key = samples.length - index;
                    return (
                      <li key={key}>
                        <div className="biz-row">
                          <time>{time(sample.receivedAtMs)}</time>
                          <b>{sample.gapMs == null ? "首包" : duration(sample.gapMs)}</b>
                        </div>
                        {(sample.hardwareCode || sample.firmwareVersion) && (
                          <div className="id-muted">
                            {sample.hardwareCode && `硬件 ${sample.hardwareCode}`}{" "}
                            {sample.firmwareVersion && `固件 ${sample.firmwareVersion}`}
                          </div>
                        )}
                      </li>
                    );
                  },
                )}
            </ol>
          ) : (
            <p className="biz-empty">该时段暂无心跳样本</p>
          )}
          {shown < samples.length && (
            <Button
              onClick={
                // 逐批展开较长记录，不一次挂载上万条 DOM。
                () => setShown(shown + 50)
              }
            >
              查看更多样本
            </Button>
          )}
        </>
      )}
    </div>
  );
}

// 待核实的时长不纳入累计，保留每段的实际起止证据。
function Usage({ id }: { id: string }) {
  const f = useFilter(10);
  const query = useRead(
    ["devices", "usage", id, f.page, f.pageSize],
    // 服务器按设备范围分页并汇总。
    (signal) => api.getDeviceUsage({ id, page: f.page, pageSize: f.pageSize }, signal),
  );
  const data = query.data;
  return (
    <div className="biz-section">
      <Loading query={query} />
      {data && (
        <>
          <div className="biz-inset biz-row">
            <div>
              <div className="biz-overline">完整使用时长</div>
              <strong className="biz-number">{duration(data.completedMs)}</strong>
            </div>
            <Badge tone={data.unresolved ? "warning" : "neutral"}>
              待核实 {data.unresolved} 段
            </Badge>
          </div>
          <ol className="biz-story">
            {data.items.map(
              // 只有明确结束的时段才展示已完成时长。
              (item) => (
                <li key={item.id}>
                  <div className="biz-row">
                    <b>{states[item.status] ?? item.status}</b>
                    {item.status === "completed" && item.endedAtMs !== undefined && (
                      <span>{duration(item.endedAtMs - item.startedAtMs)}</span>
                    )}
                  </div>
                  <p>
                    {time(item.startedAtMs)} — {time(item.endedAtMs)}
                  </p>
                  <span className="id-muted">
                    {item.modeValue !== undefined && `模式 ${item.modeValue}`} {item.endReason}
                  </span>
                </li>
              ),
            )}
          </ol>
          <Pagination {...f.pagination} total={data.total} />
        </>
      )}
    </div>
  );
}

const names: Record<string, string> = {
  start: "启动",
  stop: "停止",
  mode: "切换模式",
  rhythm: "律动档位",
  queued: "排队中",
  sent: "已发送",
  ack: "已应答",
  timeout: "设备应答超时",
  failed: "派发失败",
};

// 具体指令与目标在确认前冻结，收到未知结果后保留请求号。
interface Dispatch {
  kind: "start" | "stop" | "mode";
  requestId: string;
}

// 只有实际应答才能计算延迟，网络超时不当作设备超时。
export function CommandEvidence({ item }: { item: api.OpsCommand }) {
  const unknown = item.reason === "outcome_unknown";
  return (
    <article className="biz-block">
      <div className="biz-row">
        <h3>{names[item.command] ?? item.command.replace("mode:", "模式 ")}</h3>
        <Badge tone={unknown ? "warning" : item.status === "ack" ? "success" : "neutral"}>
          {unknown ? "结果未知，待核实" : (names[item.status] ?? item.status)}
        </Badge>
      </div>
      <p className="id-code">{item.requestId}</p>
      <Line label="创建">{time(item.createdAtMs)}</Line>
      {item.sentAtMs !== undefined && <Line label="发送">{time(item.sentAtMs)}</Line>}
      {item.ackAtMs !== undefined && <Line label="应答">{time(item.ackAtMs)}</Line>}
      {item.status === "ack" &&
        item.sentAtMs !== undefined &&
        item.ackAtMs !== undefined &&
        item.ackAtMs >= item.sentAtMs && (
          <Line label="通信延迟">{item.ackAtMs - item.sentAtMs} 毫秒</Line>
        )}
      {item.reason && !unknown && <Line label="原因">{item.reason}</Line>}
    </article>
  );
}

// 运行指令只在具备动作和有效设备能力时开放，回查只走读取接口。
export function Commands({
  id,
  enabled,
  close,
}: {
  id: string;
  enabled: boolean;
  close: () => void;
}) {
  const { can } = useAccess();
  const sending = can("device_command.send"),
    reading = can("device_command.read");
  const caps = useRead(
    ["devices", "capabilities", id],
    // 先读取服务端计算的单机能力。
    (signal) => getFleetCapabilities({ id }, signal),
    sending && enabled,
  );
  const [draft, setDraft] = useState<Dispatch>();
  const [request, setRequest] = useState("");
  const [receipt, setReceipt] = useState<api.OpsCommand>();
  const f = useFilter(10);
  const commands = useRead(
    ["devices", "commands", id, f.keyword, f.page, f.pageSize],
    // 精确按请求号查证，绝不重放写入。
    (signal) =>
      api.listDeviceCommands(
        { id, requestId: f.keyword || undefined, page: f.page, pageSize: f.pageSize },
        signal,
      ),
    reading,
  );
  // 同一确认面板只能产生一个请求号。
  function choose(kind: Dispatch["kind"]) {
    setDraft({ kind, requestId: crypto.randomUUID() });
  }
  // 核验失败后保留可查证的请求号，拒绝请求由原表单提示。
  async function dispatch(data: FormData) {
    if (!draft) return;
    const { requestId, kind } = draft;
    const input = { id, requestId };
    setRequest(requestId);
    setReceipt(undefined);
    try {
      const result =
        kind === "start"
          ? await api.startDeviceRun(input)
          : kind === "stop"
            ? await api.stopDeviceRun(input)
            : await api.applyDeviceMode({ ...input, modeValue: Number(field(data, "mode")) });
      if (result.requestId !== requestId) throw new Error("请求号不匹配");
      setReceipt(result);
    } catch (error) {
      if (rejectedBeforeDispatch(error)) setRequest("");
      throw error;
    }
  }
  // 已返回流水时更新证据，未知结果不得自动再次派发。
  async function verify() {
    if (!request) return;
    if (f.keyword !== request || f.page !== 1) {
      f.search(request);
      return;
    }
    await commands.refetch();
  }
  const checked = commands.data?.items.find(
    // 仅以相同请求号的最新查询为证据。
    (item) => item.requestId === request,
  );
  const latest = checked ?? receipt;
  const unresolved =
    !!request &&
    (!latest ||
      latest.reason === "outcome_unknown" ||
      !["ack", "failed", "timeout"].includes(latest.status));
  const allowed = new Set(
    caps.data?.items
      .filter(
        // 总开关、型号和例外以服务端生效值为准。
        (item) => item.effective,
      )
      .map(
        // 只检查当前动作对应的能力编码。
        (item) => item.code,
      ),
  );
  return (
    <Drawer title="指令与应答" description={`设备 #${id}`} onClose={close}>
      <div className="id-stack">
        {sending && (
          <>
            <Loading query={caps} />
            {!enabled ? (
              <Notice tone="warning">仅可操作已确认启用的设备。</Notice>
            ) : (
              <div className="id-row">
                {allowed.has("run_control") && (
                  <>
                    <Button
                      disabled={unresolved}
                      onClick={
                        // 不在首次点击时下发。
                        () => choose("start")
                      }
                    >
                      <Play />
                      启动
                    </Button>
                    <Button
                      disabled={unresolved}
                      onClick={
                        // 停止也须核对同一台设备。
                        () => choose("stop")
                      }
                    >
                      <Square />
                      停止
                    </Button>
                  </>
                )}
                {allowed.has("mode_control") && (
                  <Button
                    disabled={unresolved}
                    onClick={
                      // 模式值在确认表单内指定。
                      () => choose("mode")
                    }
                  >
                    <SlidersHorizontal />
                    切换模式
                  </Button>
                )}
                {caps.data && !allowed.has("run_control") && !allowed.has("mode_control") && (
                  <Notice>该设备没有生效的运行或模式控制能力。</Notice>
                )}
              </div>
            )}
          </>
        )}
        {request && (
          <div className="biz-section">
            {unresolved && (
              <Notice tone="warning">
                {latest?.status === "sent" && latest.reason !== "outcome_unknown"
                  ? "已发送，等待应答"
                  : "结果未知"}
                ，请先核对应答和最近心跳，勿重复下发。<p className="id-code">{request}</p>
              </Notice>
            )}
            {receipt && !checked && <CommandEvidence item={receipt} />}
            {reading && (
              <Button busy={commands.isFetching} onClick={verify}>
                回查应答
              </Button>
            )}
          </div>
        )}
        {reading && (
          <>
            <div className="biz-row">
              <h3>
                <Clock3 size={16} className="inline" /> 通信记录
              </h3>
              <Refresh query={commands} />
            </div>
            <SearchBar label="按请求号回查" onSearch={f.search} />
            <Loading query={commands} empty={commands.data?.total === 0 && "暂无对应流水"} />
            {commands.data?.items.map(
              // 流水始终由服务端返回。
              (item) => (
                <CommandEvidence key={item.id} item={item} />
              ),
            )}
            {commands.data && <Pagination {...f.pagination} total={commands.data.total} />}
          </>
        )}
        {draft && (
          <Editor
            title={`确认${names[draft.kind]}`}
            submit={`确认${names[draft.kind]}`}
            danger
            description={`设备 #${id} · ${draft.requestId}`}
            onClose={
              // 未提交时直接取消，已提交则保留回查入口。
              () => setDraft(undefined)
            }
            disabled={request === draft.requestId}
            onSave={dispatch}
            refresh="devices"
          >
            <Notice tone="warning">
              确认后将向这台设备发送一次「{names[draft.kind]}」指令。未收到明确结果时请回查流水。
            </Notice>
            {draft.kind === "mode" && (
              <Entry type="number" min={0} max={2147483647} name="mode" label="模式值" required />
            )}
          </Editor>
        )}
      </div>
    </Drawer>
  );
}
