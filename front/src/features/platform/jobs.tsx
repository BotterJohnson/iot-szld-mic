import { CalendarClock, Logs, Play, Plus, Power, Timer } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/jobs";
import { ApiError } from "@/api/session";
import { field, seconds, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Choice,
  Drawer,
  Editor,
  Enabled,
  Entry,
  Line,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
} from "../shared/ui";
import { inspectCron } from "./cron";
import "./platform.css";

const purge = "platform.purge_expired";
const handlers: Record<string, string> = {
  "platform.audit_counts": "近 24 小时审计计数",
  [purge]: "清理到期日志",
};
const status: Record<string, string> = {
  queued: "排队中",
  running: "运行中",
  skipped: "已跳过",
  success: "执行成功",
  failed: "执行失败",
  timeout: "执行超时",
};
const triggers: Record<string, string> = {
  manual: "手动触发",
  scheduled: "计划触发",
  retry: "重试",
};
const hours = Array.from(
  { length: 24 },
  // 小时列始终按当地时钟从零排列。
  (_, hour) => hour,
);

// 日内时间带展示允许的小时与每小时触发数，避免推测任务执行结果。
function Hours({ value }: { value: string }) {
  const plan = inspectCron(value);
  if (!plan) return <Notice tone="warning">请检查五段数字 Cron 的范围、日期和步长。</Notice>;
  return (
    <div className="biz-section pf-hours">
      <div className="biz-row">
        <b>日内触发时段</b>
        <span className="biz-caption">
          匹配日 · {plan.hours.length * plan.minutes.length} 个计划点
        </span>
      </div>
      <div className="pf-clock">
        {hours.map(
          // 保留文本说明，悬停或读屏可核对分钟。
          (hour) => {
            const active = plan.hours.includes(hour);
            const title =
              hour +
              " 时 · " +
              (active
                ? plan.minutes.length === 60
                  ? "每分钟"
                  : `第 ${plan.minutes.join("、")} 分钟`
                : "未安排");
            return (
              <span key={hour} title={title} data-active={active}>
                <span className="sr-only">{title}</span>
              </span>
            );
          },
        )}
      </div>
      <div className="pf-ticks biz-caption">
        <span>00</span>
        <span>06</span>
        <span>12</span>
        <span>18</span>
        <span>24</span>
      </div>
      <div className="biz-caption">
        {plan.either ? "日期或星期匹配其一即可。" : ""}所选小时的
        {plan.minutes.length === 60 ? "每分钟" : `第 ${plan.minutes.join("、")} 分钟`}触发。
      </div>
    </div>
  );
}

// 任务保存只创建停用定义，处理器来自服务端注册表并按额外授权收敛。
function Definition({
  item,
  choices,
  close,
}: {
  item?: api.JobView;
  choices: string[];
  close: () => void;
}) {
  const [expression, set] = useState(item?.cronExpr ?? "0 * * * *");
  const [handler, pick] = useState(item?.handlerKey ?? choices[0] ?? "");
  const cron = expression.trim();
  return (
    <Editor
      title={item ? "编辑任务" : "新增任务"}
      onClose={close}
      refresh="platform-jobs"
      disabled={!inspectCron(cron) || !choices.includes(handler)}
      onSave={
        // 完整定义不含启用状态，时区和时限显式提交。
        async (data) => {
          const values = {
            name: field(data, "name"),
            handlerKey: handler,
            cronExpr: cron,
            timezone: field(data, "zone"),
            timeoutSeconds: Number(field(data, "timeout")),
            maxRetries: Number(field(data, "retries")),
            retryDelaySeconds: Number(field(data, "delay")),
            overlapPolicy: field(data, "overlap"),
          };
          return item
            ? api.updatePlatformJob({ id: item.id, ...values })
            : api.createPlatformJob({ code: field(data, "code"), ...values });
        }
      }
    >
      <div className="id-grid biz-wide">
        <Entry label="任务名称" required name="name" defaultValue={item?.name} maxLength={100} />
        <Entry
          label="任务编码"
          name="code"
          required
          readOnly={!!item}
          defaultValue={item?.code}
          maxLength={64}
          pattern="[a-z](?:[a-z0-9._]|-)*"
        />
        <Choice
          label="处理器"
          value={handler}
          required
          onChange={
            // 清理处理器单独显示触发风险。
            (e) => pick(e.target.value)
          }
        >
          {choices.map(
            // 只可选择固定注册处理器。
            (key) => (
              <option value={key} key={key}>
                {handlers[key]}
              </option>
            ),
          )}
        </Choice>
        <Entry
          label="任务时区"
          name="zone"
          required
          defaultValue={item?.timezone ?? "Asia/Shanghai"}
          maxLength={64}
        />
      </div>
      {handler === purge && <PurgeRisk />}
      <Entry
        label="Cron 表达式"
        required
        value={expression}
        maxLength={128}
        placeholder="分 时 日 月 星期"
        onChange={
          // 文本变化仅改变本地预览。
          (e) => set(e.target.value)
        }
      />
      <p className="biz-caption">
        分、时、日、月、星期用单个空格分隔。支持 *、逗号、区间和步长，0 和 7 都是周日。
      </p>
      <Hours value={cron} />
      <div className="id-grid">
        <Entry
          label="超时（秒）"
          type="number"
          name="timeout"
          required
          min={1}
          max={86400}
          defaultValue={item?.timeoutSeconds ?? 300}
        />
        <Choice
          label="重叠策略"
          name="overlap"
          defaultValue={item?.overlapPolicy ?? "skip"}
          items={[
            ["skip", "跳过重叠"],
            ["queue", "依序排队"],
          ]}
        />
        <Entry
          label="最多额外重试次数"
          type="number"
          name="retries"
          required
          min={0}
          max={10}
          defaultValue={item?.maxRetries ?? 0}
        />
        <Entry
          label="重试间隔（秒）"
          type="number"
          name="delay"
          required
          min={1}
          max={86400}
          defaultValue={item?.retryDelaySeconds ?? 60}
        />
      </div>
      {!item && <Notice>新建任务默认停用。请核对后再单独启用。</Notice>}
    </Editor>
  );
}

// 只在明确选择清理处理器时解释其作用范围。
function PurgeRisk() {
  return (
    <Notice tone="warning">
      此处理器每次对登录、操作和任务日志各清理最多 200 条已到期记录。删除后无法通过接口撤销。
    </Notice>
  );
}

// 任务列表和运行回查共用日志时间线，按运行标识查看多次尝试。
function LogTimeline({ initial }: { initial?: api.JobLogPage }) {
  const filter = useFilter();
  const [params, change] = useState<api.JobLogPage>(initial ?? {});
  const query = useRead(
    ["platform-job-logs", params, filter.page, filter.pageSize],
    // 时间线仅在主动刷新或调整条件时读取。
    (signal) =>
      api.listPlatformJobLogs({ ...params, page: filter.page, pageSize: filter.pageSize }, signal),
  );
  return (
    <div className="id-stack biz-wide">
      <form
        className="pf-inline"
        onSubmit={
          // 任务编号和批次键都采用精确匹配。
          (e) => {
            e.preventDefault();
            const data = new FormData(e.currentTarget);
            change({
              jobId: field(data, "jobId") || undefined,
              runKey: field(data, "runKey") || undefined,
              status: field(data, "status") || undefined,
            });
            filter.reset();
          }
        }
      >
        <Entry
          label="任务编号"
          name="jobId"
          pattern="-?[0-9]+"
          maxLength={20}
          defaultValue={params.jobId}
        />
        <Entry
          label="运行标识"
          name="runKey"
          defaultValue={params.runKey}
          maxLength={100}
          pattern="(?:manual:[0-9a-f]{64}|scheduled:[0-9]+)"
        />
        <Choice
          label="执行状态"
          name="status"
          items={[["", "全部状态"], ...Object.entries(status)]}
        />
        <Button type="submit">查询</Button>
        <Refresh query={query} />
      </form>
      <Loading query={query} empty={query.data?.total === 0 && "没有符合条件的任务日志"} />
      <ol className="biz-story">
        {query.data?.items.map(
          // 按服务端实际状态标记每次尝试，摘要缺失不还原历史正文。
          (row) => (
            <li
              key={row.id}
              data-tone={
                row.status === "success"
                  ? "success"
                  : ["failed", "timeout"].includes(row.status)
                    ? "danger"
                    : row.status === "skipped"
                      ? "unknown"
                      : "info"
              }
            >
              <div className="biz-row">
                <div className="id-row">
                  <b>任务 #{row.jobId}</b>
                  <Badge>
                    {triggers[row.triggerType] ?? row.triggerType} · 第 {row.attempt} 次尝试
                  </Badge>
                </div>
                <Badge
                  tone={
                    row.status === "success"
                      ? "success"
                      : ["failed", "timeout"].includes(row.status)
                        ? "danger"
                        : "neutral"
                  }
                >
                  {status[row.status] ?? row.status}
                </Badge>
              </div>
              <span className="pf-code">{row.runKey || "未提供运行标识"}</span>
              <span className="biz-caption">
                计划 {seconds(row.scheduledAt)}
                {row.startedAt !== undefined && ` · 开始 ${seconds(row.startedAt)}`}
                {row.finishedAt !== undefined && ` · 结束 ${seconds(row.finishedAt)}`}
              </span>
              {row.expiresAt !== undefined && (
                <span className="biz-caption">保留至 {seconds(row.expiresAt)}</span>
              )}
              {row.summary && <p>{row.summary}</p>}
            </li>
          ),
        )}
      </ol>
      {query.data && <Pagination {...filter.pagination} total={query.data.total} />}
    </div>
  );
}

// 任务日志独立菜单不依赖任务定义的读取授权。
export function JobLogs() {
  return (
    <Page title="任务日志" actions={<span className="biz-caption">北京时间</span>}>
      <LogTimeline />
    </Page>
  );
}

// 任务定义、启停和当前触发请求相互隔离。
type JobAction =
  | { kind: "edit" | "switch"; item: api.JobView }
  | { kind: "new" }
  | { kind: "run"; item: api.JobView; requestId: string };
// 保留已登记或结果未知的请求与任务对应关系。
interface Run {
  jobId: string;
  requestId: string;
  reply?: api.JobTriggered;
}

// 手动任务按请求号去重，网络失败保持原号，不重新触发。
function JobConfirmation({
  action,
  choices,
  close,
  finished,
}: {
  action: JobAction;
  choices: string[];
  close: () => void;
  finished: (result: Run) => void;
}) {
  if (action.kind === "new" || action.kind === "edit")
    return (
      <Definition
        choices={choices}
        item={action.kind === "edit" ? action.item : undefined}
        close={close}
      />
    );
  const { item } = action;
  const running = action.kind === "run";
  const verb = running ? "触发" : item.enabled ? "停用" : "启用";
  return (
    <Editor
      title={`${verb}任务`}
      submit={`确认${verb}`}
      danger={item.handlerKey === purge || (!running && item.enabled)}
      onClose={close}
      refresh={["platform-jobs", "platform-job-logs"]}
      onSave={
        // 提交与执行是两个阶段，登记成功后按返回的批次回查。
        async () => {
          if (!running) return api.setPlatformJobEnabled({ id: item.id, enabled: !item.enabled });
          const run = { jobId: item.id, requestId: action.requestId };
          try {
            const reply = await api.triggerPlatformJob({
              id: item.id,
              requestId: action.requestId,
            });
            finished({ ...run, reply });
          } catch (error) {
            if (
              !(error instanceof ApiError) ||
              error.status === 0 ||
              error.status >= 500 ||
              error.kind === "invalid"
            )
              finished(run);
            throw error;
          }
        }
      }
    >
      <div className="biz-block">
        <Line label="任务">{item.name}</Line>
        <Line label="编号">{item.id}</Line>
        <Line label="处理器">{item.handlerKey}</Line>
        <Line label="重叠策略">{item.overlapPolicy === "skip" ? "跳过" : "排队"}</Line>
        {running && <Line label="请求号">{action.requestId}</Line>}
      </div>
      {item.handlerKey === purge && <PurgeRisk />}
      <Notice>
        {running
          ? "确认后登记一次手动运行。请通过任务日志核实执行结果。"
          : item.enabled
            ? "停用将跳过排队中的尝试，已经运行的尝试可继续结束。"
            : "启用后服务将按任务时区和 Cron 表达式排期。"}
      </Notice>
    </Editor>
  );
}

// 任务工作区保留各定义的独立运行回执，调度写操作严格按处理器授权。
export function Jobs() {
  const { can } = useAccess();
  const [state, set] = useState("");
  const filter = useFilter();
  const [action, edit] = useState<JobAction>();
  const [logs, open] = useState<api.JobLogPage>();
  const [selected, select] = useState("");
  const [runs, store] = useState<Record<string, Run>>({});
  const params = { ...filter.params, enabled: state ? state === "on" : undefined };
  const query = useRead(
    ["platform-jobs", params],
    // 任务和注册表由同一请求返回。
    (signal) => api.listPlatformJobs(params, signal),
  );
  const list = query.data;
  const choices =
    list?.handlers.filter(
      // 不执行未注册的名称，涉及清理时须额外具有保留管理权限。
      (key) =>
        key === "platform.audit_counts" || (key === purge && can("platform_retention.manage")),
    ) ?? [];
  const current =
    list?.items.find(
      // 切换状态或翻页仍按稳定编号选择，不复用旧定义。
      (item) => item.id === selected,
    ) ?? list?.items[0];
  const run = current ? runs[current.id] : undefined;
  const allowed = !!current && choices.includes(current.handlerKey);
  const write = can("platform_job.write");
  return (
    <Page
      title="定时任务"
      actions={
        <>
          <Refresh query={query} />
          {write && choices.length > 0 && (
            <Button
              variant="primary"
              onClick={
                // 新定义独立创建，之后需显式启用。
                () => edit({ kind: "new" })
              }
            >
              <Plus />
              新增任务
            </Button>
          )}
        </>
      }
    >
      <div className="biz-tools">
        <SearchBar
          label="任务编码或名称"
          onSearch={
            // 改变关键词后重新定位。
            (value) => {
              filter.search(value);
              select("");
            }
          }
        />
        <Switcher
          label="任务状态"
          value={state}
          items={[
            ["", "全部"],
            ["on", "已启用"],
            ["off", "已停用"],
          ]}
          onChange={
            // 以服务器状态过滤，不根据下一次运行时间判定。
            (v) => {
              set(v);
              select("");
              filter.reset();
            }
          }
        />
      </div>
      <Loading query={query} empty={list?.total === 0 && "暂无匹配的定时任务"} />
      {list && current && (
        <div className="biz-split">
          <div className="biz-rail">
            {list.items.map(
              // 按名称和编码呈现任务入口。
              (item) => (
                <button
                  className="biz-option"
                  key={item.id}
                  type="button"
                  aria-pressed={item.id === current.id}
                  onClick={
                    // 选择任务只更新右侧详情。
                    () => select(item.id)
                  }
                >
                  <CalendarClock size={16} />
                  <span>
                    <strong>{item.name}</strong>
                    <small>
                      {item.code} · {item.enabled ? "启用" : "停用"}
                    </small>
                  </span>
                </button>
              ),
            )}
          </div>
          <div className="id-stack">
            <div className="pf-group">
              <div className="biz-row">
                <div className="id-row">
                  <h2>{current.name}</h2>
                  <Enabled value={current.enabled} />
                </div>
                {can("platform_job_log.read") && (
                  <Button
                    onClick={
                      // 从任务定义查看全部历史尝试。
                      () => open({ jobId: current.id })
                    }
                  >
                    <Logs />
                    任务日志
                  </Button>
                )}
              </div>
              <div className="pf-code">
                {current.code} · {current.handlerKey} · #{current.id}
              </div>
            </div>
            <div className="biz-row">
              <div className="id-row">
                <Timer size={17} />
                <b>{current.cronExpr}</b>
                <span className="biz-caption">{current.timezone}</span>
              </div>
              <span className="biz-caption">
                {current.enabled ? `下次运行（北京时间） ${seconds(current.nextRunAt)}` : "未排期"}
              </span>
            </div>
            <Hours value={current.cronExpr} />
            <div className="biz-block">
              <Line label="处理器">{handlers[current.handlerKey] ?? current.handlerKey}</Line>
              <Line label="超时">{current.timeoutSeconds} 秒</Line>
              <Line label="额外重试">
                {current.maxRetries
                  ? `${current.maxRetries} 次 · 间隔 ${current.retryDelaySeconds} 秒`
                  : "不重试"}
              </Line>
              <Line label="重叠策略">
                {current.overlapPolicy === "skip" ? "跳过重叠" : "依序排队"}
              </Line>
            </div>
            {current.handlerKey === purge && <PurgeRisk />}
            <div className="id-row">
              {allowed && write && (
                <>
                  {!current.enabled && (
                    <Button
                      onClick={
                        // 启用中的定义禁止编辑。
                        () => edit({ kind: "edit", item: current })
                      }
                    >
                      编辑任务
                    </Button>
                  )}
                  <Button
                    onClick={
                      // 先核对当前定义与启停影响。
                      () => edit({ kind: "switch", item: current })
                    }
                  >
                    <Power />
                    {current.enabled ? "停用任务" : "启用任务"}
                  </Button>
                </>
              )}
              {allowed && can("platform_job.run") && current.enabled && (
                <Button
                  variant="primary"
                  disabled={!!run && !run.reply}
                  onClick={
                    // 每次用户明确发起的触发使用固定请求号。
                    () => edit({ kind: "run", item: current, requestId: crypto.randomUUID() })
                  }
                >
                  <Play />
                  立即触发
                </Button>
              )}
            </div>
            {run && (
              <div className="biz-inset biz-section">
                <b>
                  {run.reply
                    ? (run.reply.created ? "已登记" : "已有记录") +
                      " · " +
                      (status[run.reply.status] ?? run.reply.status)
                    : "结果未知，请先查任务日志"}
                </b>
                <span className="pf-code">{run.reply?.runKey ?? run.requestId}</span>
                {run.reply && can("platform_job_log.read") && (
                  <Button
                    onClick={
                      // 只按本次响应中的运行标识查询。
                      () => open({ jobId: run.jobId, runKey: run.reply?.runKey })
                    }
                  >
                    查看本次日志
                  </Button>
                )}
              </div>
            )}
          </div>
        </div>
      )}
      {list && <Pagination total={list.total} {...filter.pagination} />}
      {action && (
        <JobConfirmation
          action={action}
          choices={choices}
          close={
            // 关闭确认面板后保留当前定义。
            () => edit(undefined)
          }
          finished={
            // 按任务编号区分各自的运行回执。
            (value) =>
              store(
                // 保留其他定义的最近一次回查入口。
                (previous) => ({ ...previous, [value.jobId]: value }),
              )
          }
        />
      )}
      {logs && can("platform_job_log.read") && (
        <Drawer
          title="任务日志"
          description="北京时间"
          onClose={
            // 关闭日志后回到原任务。
            () => open(undefined)
          }
        >
          <LogTimeline initial={logs} />
        </Drawer>
      )}
    </Page>
  );
}
