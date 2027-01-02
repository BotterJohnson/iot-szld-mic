import { CalendarDays, Crosshair, Settings2 } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/location";
import { validId } from "@/api/id";
import {
  field,
  rejectedBeforeDispatch,
  seconds,
  useAccess,
  useFilter,
  useRead,
} from "../shared/data";
import {
  Badge,
  Button,
  CheckField,
  Drawer,
  Editor,
  Entry,
  InputError,
  Line,
  Loading,
  Notice,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
} from "../shared/ui";
import "./location.css";

// 从设备详情和定位列表进入同一单机设置与日历。
export function LocationDrawer({ id, close }: { id: string; close: () => void }) {
  return (
    <Drawer title="设备定位" description={`设备 #${id}`} onClose={close}>
      <div className="biz-wide">
        <LocationDetail id={id} />
      </div>
    </Drawer>
  );
}

// 任务需有明确终态，未知回执不能解除核对提示。
function locationSettled(task: api.LocationTask) {
  return (
    task.reason !== "outcome_unknown" && ["success", "failed", "cancelled"].includes(task.status)
  );
}

// 策略总开关、单机开关和实际任务分别展示。
export function LocationDetail({ id }: { id: string }) {
  const { can } = useAccess();
  const [view, setView] = useState("tasks");
  const [edit, setEdit] = useState(false);
  const [prompt, setPrompt] = useState("");
  const [lookup, setLookup] = useState("");
  const [resolved, setResolved] = useState(false);
  const query = useRead(
    ["location", "setting", id],
    // 绑定以当前设备的实际配置为准。
    (signal) => api.getLocationSetting({ id }, signal),
  );
  const setting = query.data;
  // 手动请求不因 HTTP 超时重发，使用原编号回查。
  async function request() {
    let settled = false;
    try {
      const result = await api.requestLocation({ id, requestId: prompt });
      if (result.deviceId !== id || result.requestId !== prompt) throw new Error("定位任务不匹配");
      settled = locationSettled(result);
    } catch (error) {
      if (!rejectedBeforeDispatch(error)) trackRequest(false);
      throw error;
    }
    trackRequest(settled);
  }
  // 提交完成或出现不确定结果后再按编号读取任务，避免抢先查到空记录。
  function trackRequest(settled: boolean) {
    setResolved(settled);
    setView("tasks");
    setLookup(prompt);
  }
  return (
    <div className="id-stack">
      <Loading query={query} />
      {setting && (
        <section className="biz-block">
          <div className="biz-row">
            <h3>{setting.policyId ? `策略 #${setting.policyId}` : "尚未绑定策略"}</h3>
            <div className="id-row">
              {can("location.configure") && (
                <Button
                  onClick={
                    // 打开单机计划设置，不改变全局预算。
                    () => setEdit(true)
                  }
                >
                  <Settings2 />
                  设置定位
                </Button>
              )}
              {can("location.request") && (
                <Button
                  variant="primary"
                  disabled={!setting.policyId || (!!lookup && !resolved)}
                  onClick={
                    // 仅点击才生成本次请求号。
                    () => setPrompt(crypto.randomUUID())
                  }
                >
                  <Crosshair />
                  手动定位
                </Button>
              )}
            </div>
          </div>
          <Line label="自动调度">
            策略{setting.policyEnabled ? "开" : "关"} · 单机{setting.enabled ? "开" : "关"}
          </Line>
          <Line label="下次计划">{seconds(setting.nextAt)}</Line>
          {edit && (
            <SettingForm
              item={setting}
              close={
                // 关闭时不发起定位。
                () => setEdit(false)
              }
            />
          )}
        </section>
      )}
      <Switcher
        label="定位记录"
        value={view}
        onChange={setView}
        items={[
          ["tasks", "任务记录"],
          ["calendar", "定位日历"],
        ]}
      />
      {view === "calendar" ? (
        <Calendar id={id} />
      ) : (
        <LocationTasks
          key={lookup}
          id={id}
          lookup={lookup}
          resolved={resolved}
          resolve={
            // 只有读取到明确终态后才允许新的请求。
            () => setResolved(true)
          }
        />
      )}
      {prompt && (
        <Editor
          title="确认手动定位"
          description={`设备 #${id}`}
          submit="确认定位"
          danger
          onClose={
            // 关闭不会导致重发。
            () => setPrompt("")
          }
          refresh="location"
          disabled={lookup === prompt}
          onSave={request}
        >
          <Notice tone="warning">
            可能消耗一次策略月额度。提交后请核对实际任务状态，结果未知时只回查原任务。
          </Notice>
          <Line label="请求号">{prompt}</Line>
        </Editor>
      )}
    </div>
  );
}

// 日期输入按北京时间解释，关闭时必须省略下次计划。
function SettingForm({ item, close }: { item: api.LocationSetting; close: () => void }) {
  const { can } = useAccess();
  const policies = useRead(
    ["location", "candidates"],
    // 只在获得策略读取授权后提供候选项。
    (signal) => api.listLocationPolicies({ pageSize: 100 }, signal),
    can("location_policy.read"),
  );
  const [enabled, setEnabled] = useState(item.enabled);
  return (
    <Editor
      title="单机定位设置"
      description={`设备 #${item.deviceId}`}
      onClose={close}
      refresh="location"
      onSave={
        // 有效时间上限和预算由服务端实时校验。
        (data) => {
          const policyId = field(data, "policyId"),
            date = field(data, "nextAt");
          if (!validId(policyId)) throw new InputError("请选择有效的策略编号");
          const nextAt =
            enabled && date ? Math.floor(Date.parse(`${date}+08:00`) / 1000) : undefined;
          if (
            nextAt !== undefined &&
            (!Number.isSafeInteger(nextAt) || nextAt < Math.floor(Date.now() / 1000))
          )
            throw new InputError("下次计划不能早于现在");
          return api.setLocationSetting({ id: item.deviceId, enabled, policyId, nextAt });
        }
      }
    >
      <Entry
        label="策略编号"
        list="location-policy-list"
        defaultValue={item.policyId}
        name="policyId"
        required
      />
      <datalist id="location-policy-list">
        {policies.data?.items.map(
          // 未启用的总开关仍应可识别。
          (p) => (
            <option key={p.id} value={p.id}>
              {p.name} · {p.enabled ? "开启" : "关闭"}
            </option>
          ),
        )}
      </datalist>
      <Loading query={policies} />
      <CheckField
        label="启用单机自动定位"
        checked={enabled}
        onChange={
          // 关闭后清空计划输入。
          (e) => setEnabled(e.target.checked)
        }
      />
      {enabled && (
        <Entry
          type="datetime-local"
          label="下次计划（北京时间）"
          name="nextAt"
          hint="留空时按系统当前时间重新推算一个周期。"
        />
      )}
    </Editor>
  );
}

const statuses: Record<string, string> = {
  success: "成功",
  failed: "失败",
  cancelled: "已取消",
  running: "执行中",
  pending: "待核实",
};

// 任务读取只做查询，即使未知也不会触发新的定位。
function LocationTasks({
  id,
  lookup,
  resolved,
  resolve,
}: {
  id: string;
  lookup: string;
  resolved: boolean;
  resolve: () => void;
}) {
  const f = useFilter(10);
  const [filter, setFilter] = useState(lookup);
  const query = useRead(
    ["location", "tasks", id, filter, f.page, f.pageSize],
    // 未结任务只重新读取进度。
    (signal) =>
      api.listLocationTasks(
        { id, requestId: filter || undefined, page: f.page, pageSize: f.pageSize },
        signal,
      ),
  );
  const evidence = query.data?.items.find(
    // 验证原请求号的终态后才解除待核对提示。
    (t) => t.requestId === lookup && t.deviceId === id && locationSettled(t),
  );
  return (
    <div className="biz-section">
      {lookup && !resolved && (
        <Notice tone={evidence ? "success" : "warning"}>
          {evidence ? "已查到终态，请核对记录。" : "待核对原请求，请勿重复发起定位。"}
          <p className="id-code">{lookup}</p>
          <Button
            onClick={
              // 只切换到请求号查询或确认已查到的结果。
              () => {
                if (evidence) resolve();
                else {
                  setFilter(lookup);
                  f.reset();
                  if (filter === lookup) void query.refetch();
                }
              }
            }
          >
            {evidence ? "已核对" : "按原编号回查"}
          </Button>
        </Notice>
      )}
      <div className="biz-row">
        <SearchBar
          label="按定位请求号查询"
          onSearch={
            // 精确查询原任务，清空时恢复所有记录。
            (value) => {
              setFilter(value);
              f.reset();
            }
          }
        />
        <Refresh query={query} />
      </div>
      {filter && (
        <Button
          variant="link"
          onClick={
            // 清除原请求号筛选。
            () => {
              setFilter("");
              f.reset();
            }
          }
        >
          查看全部任务
        </Button>
      )}
      <Loading query={query} empty={query.data?.total === 0 && "暂无定位任务"} />
      <ol className="biz-story">
        {query.data?.items.map(
          // 依据任务状态显示结果，区分自动计划和手动请求。
          (t) => (
            <li key={t.id}>
              <div className="biz-row">
                <b>
                  {t.source === "auto" ? "自动定位" : "手动定位"} · {seconds(t.scheduledAt)}
                </b>
                <Badge tone={t.status === "success" ? "success" : "warning"}>
                  {t.reason === "outcome_unknown" ? "结果未知" : (statuses[t.status] ?? t.status)}
                </Badge>
              </div>
              <span className="id-code">{t.requestId}</span>
              <p>
                开始 {seconds(t.startedAt)} · 结束 {seconds(t.finishedAt)}
              </p>
              {t.reason && (
                <span>
                  {t.reason === "provider_rejected"
                    ? "渠道拒绝"
                    : t.reason === "outcome_unknown"
                      ? "渠道结果待核实"
                      : t.reason}
                </span>
              )}
            </li>
          ),
        )}
      </ol>
      {query.data && <Pagination {...f.pagination} total={query.data.total} />}
    </div>
  );
}

// 以网关给出的北京自然日为准，未来计划不计入已成功次数。
function Calendar({ id }: { id: string }) {
  const query = useRead(
    ["location", "calendar", id],
    // 固定九十日窗口由服务端生成。
    (signal) => api.getLocationCalendar({ id }, signal),
  );
  const [selected, setSelected] = useState("");
  const data = query.data;
  const days = data?.days ?? [];
  let success = 0,
    planned = 0;
  for (const day of days) {
    if (day.date <= (data?.today ?? "")) success += day.success;
    else planned += day.planned;
  }
  const day =
    days.find(
      // 用户点击日期后显示精确次数，首次默认今天。
      (d) => d.date === (selected || data?.today),
    ) ?? days[0];
  return (
    <section className="biz-block biz-section">
      <Loading query={query} />
      {data && (
        <>
          <div className="biz-row">
            <h3>
              <CalendarDays size={16} className="inline" /> 90 天 · 北京时间
            </h3>
            <Badge tone="success">实际成功 {success} 次</Badge>
            <Badge tone="info">未来计划 {planned} 次</Badge>
          </div>
          <div className="loc-calendar">
            {days.map(
              // 实际、异常、计划同时以图案和可访问名称区分。
              (item) => {
                const future = item.date > data.today;
                const value = future
                  ? `计划 ${item.planned}`
                  : `成功 ${item.success}，失败 ${item.failed}，待核实 ${item.pending}`;
                return (
                  <button
                    type="button"
                    key={item.date}
                    aria-label={`${item.date} ${value}`}
                    title={`${item.date} ${value}`}
                    data-today={item.date === data.today}
                    aria-pressed={item.date === day?.date}
                    data-state={
                      future
                        ? item.planned
                          ? "planned"
                          : "future"
                        : item.failed
                          ? "failure"
                          : item.pending
                            ? "pending"
                            : item.success
                              ? "success"
                              : "empty"
                    }
                    onClick={
                      // 按日期更新证据栏。
                      () => setSelected(item.date)
                    }
                  >
                    {item.date.slice(-2) === "01"
                      ? `${Number(item.date.slice(5, 7))}月`
                      : item.date.slice(-2)}
                  </button>
                );
              },
            )}
          </div>
          <p className="biz-caption">
            绿色为成功，红色为失败，琥珀色待核实，蓝色虚线为计划。实际执行受月预算限制。
          </p>
          {day && (
            <div className="biz-inset" role="status">
              <b>{day.date}</b>　
              {day.date > data.today
                ? `计划 ${day.planned} 次`
                : `成功 ${day.success}　失败 ${day.failed}　待核实 ${day.pending}`}
            </div>
          )}
        </>
      )}
    </section>
  );
}
