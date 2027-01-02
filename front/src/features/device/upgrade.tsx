import { Check, ChevronRight, Pause, Play, Plus, Search } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/ota";
import { searchDevices } from "@/api/device";
import { validId } from "@/api/id";
import { seconds, terms, useAccess, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Choice,
  Drawer,
  Editor,
  Entry,
  Field,
  InputError,
  Line,
  Loading,
  Notice,
  Refresh,
  Switcher,
} from "../shared/ui";
import "./ota.css";

export const taskLabels: Record<string, string> = {
  preview: "已预览",
  approved: "待放行",
  waiting: "等待放行",
  running: "执行中",
  finished: "已结束",
  paused: "已暂停",
  closed: "已关闭",
  cancelled: "已取消",
  excluded: "已排除",
  failed: "传输失败",
  sending: "传输中",
  awaiting_ack: "等待应答",
  transferred: "传输完成",
};
const reasons: Record<string, string> = {
  device_unavailable: "设备未启用",
  no_heartbeat: "暂无心跳",
  hardware_mismatch: "硬件不匹配",
  preference_mismatch: "偏好冲突",
  already_installed: "已安装目标版本",
  timeout: "设备超时",
  offline: "设备离线",
  rejected: "设备拒绝",
  checksum: "校验失败",
  transfer_error: "传输异常",
};

// 从启用的固件中选择，支持按硬件码或版本继续搜索。
function FirmwareChoice({
  value,
  select,
  optional = false,
}: {
  value: string;
  select: (id: string) => void;
  optional?: boolean;
}) {
  const { can } = useAccess();
  const read = can("firmware.read");
  const [search, setSearch] = useState("");
  const [keyword, setKeyword] = useState("");
  const query = useRead(
    ["ota", "candidates", keyword],
    // 偏好和预览都必须重新由服务端判定硬件适配。
    (signal) => api.listFirmware({ keyword: keyword || undefined, pageSize: 100 }, signal),
    read,
  );
  if (!read)
    return (
      <Entry
        label="目标固件编号"
        value={value}
        required={!optional}
        onChange={
          // 无固件目录权限时仅提交已知的精确编号。
          (e) => select(e.target.value)
        }
      />
    );
  return (
    <div className="biz-section">
      <div className="id-row">
        <input
          className="id-control flex-1"
          type="search"
          aria-label="搜索固件"
          placeholder="版本或硬件码"
          value={search}
          onChange={
            // 输入中的检索词不改变所选固件。
            (e) => setSearch(e.target.value)
          }
        />
        <Button
          onClick={
            // 重新查询时主动清空选择，避免误用隐藏条目。
            () => {
              select("");
              setKeyword(search.trim());
            }
          }
        >
          <Search />
          筛选固件
        </Button>
      </div>
      <Loading query={query} />
      <Choice
        label="目标固件"
        value={value}
        required={!optional}
        onChange={
          // 主键用于登记，版本号仅用于展示。
          (e) => select(e.target.value)
        }
      >
        <option value="">{optional ? "不指定固件" : "请选择固件"}</option>
        {value &&
          !query.data?.items.some(
            // 不在首批候选中的已有绑定仍明确标注原主键。
            (item) => item.id === value,
          ) && <option value={value}>原固件 #{value}</option>}
        {query.data?.items.map(
          // 停用版本不可选。
          (item) => (
            <option key={item.id} value={item.id} disabled={!item.enabled}>
              {item.version} · 硬件 {item.hardwareCode}
              {!item.enabled ? "（停用）" : ""}
            </option>
          ),
        )}
      </Choice>
      {(query.data?.total ?? 0) > 100 && (
        <p className="biz-caption">仅显示前 100 条，请缩小搜索范围。</p>
      )}
    </div>
  );
}

// 单机偏好只决定适配范围，自动模式也不自动放行。
export function UpgradeSettings({ id, close }: { id: string; close: () => void }) {
  const { can } = useAccess();
  const setting = useRead(
    ["ota", "setting", id],
    // 仅查询当前设备的升级偏好。
    (signal) => api.getOtaSetting({ id }, signal),
  );
  const [mode, setMode] = useState("");
  const [firmwareId, setFirmware] = useState("");
  const [start, setStart] = useState(false);
  const item = setting.data;
  return (
    <Drawer title="升级偏好" description={`设备 #${id}`} onClose={close}>
      <div className="id-stack">
        <Loading query={setting} />
        {item && (
          <>
            <div className="biz-block">
              <Line label="偏好">{item.mode === "auto" ? "自动匹配" : "手动指定"}</Line>
              {item.firmwareId && <Line label="固件编号">{item.firmwareId}</Line>}
            </div>
            <Notice>无论哪种偏好，都需要为实际的升级任务明确放行。</Notice>
            {can("ota.configure") && (
              <Button
                onClick={
                  // 打开时载入服务器当前值。
                  () => {
                    setMode(item.mode);
                    setFirmware(item.firmwareId ?? "");
                  }
                }
              >
                编辑偏好
              </Button>
            )}
            {can("firmware.upgrade") && (
              <Button
                variant="primary"
                onClick={
                  // 单机复用同一套预览和确认流程。
                  () => setStart(true)
                }
              >
                预览单机升级
              </Button>
            )}
          </>
        )}
        {mode && (
          <Editor
            title="编辑升级偏好"
            onClose={
              // 取消编辑后恢复只读信息。
              () => setMode("")
            }
            refresh="ota"
            onSave={
              // 自动模式必须省略固件，手动允许不指定。
              () =>
                api.setOtaSetting({
                  id,
                  mode,
                  firmwareId: mode === "manual" ? firmwareId || undefined : undefined,
                })
            }
          >
            <Choice
              label="偏好模式"
              value={mode}
              items={[
                ["auto", "自动匹配"],
                ["manual", "手动指定"],
              ]}
              onChange={
                // 更改模式后不沿用隐藏的旧选项。
                (e) => {
                  setFirmware("");
                  setMode(e.target.value);
                }
              }
            />
            {mode === "manual" && (
              <FirmwareChoice optional value={firmwareId} select={setFirmware} />
            )}
          </Editor>
        )}
        {start && (
          <UpgradeFlow
            taskId="new"
            deviceId={id}
            close={
              // 返回同一台设备。
              () => setStart(false)
            }
          />
        )}
      </div>
    </Drawer>
  );
}

// 创建预览本身会写任务，成功后仅进入只读详情，批次必须单独批准。
export function UpgradeFlow({
  taskId,
  deviceId,
  close,
}: {
  taskId: string;
  deviceId?: string;
  close: () => void;
}) {
  const [id, setId] = useState(taskId);
  const [raw, setRaw] = useState(deviceId ?? "");
  const [firmwareId, select] = useState("");
  const [batch, setBatch] = useState(deviceId ? "1" : "10");
  const ids = terms(raw);
  const invalid = ids.length > 200 || !ids.every(validId);
  if (id !== "new") return <UpgradeDetail id={id} close={close} />;
  return (
    <Editor
      title={deviceId ? "单机升级预览" : "新建升级"}
      submit="创建预览任务"
      disabled={!firmwareId || invalid || !ids.length}
      refresh="ota"
      onClose={close}
      onSaved={setId}
      onSave={
        // 请求只包含已核对的有序去重设备和批次大小。
        async () => {
          if (!validId(firmwareId)) throw new InputError("请选择有效的固件编号");
          const result = await api.previewOta({
            firmwareId,
            deviceIds: ids,
            batchSize: deviceId ? 1 : Number(batch),
          });
          return result.id;
        }
      }
    >
      <div className="biz-wide biz-section">
        <FirmwareChoice value={firmwareId} select={select} />
        {!deviceId && <DevicePicker ids={ids} change={setRaw} />}
        <Field label="设备主键清单" hint="用逗号、空格或换行分隔，最多 200 台。">
          <textarea
            readOnly={!!deviceId}
            required
            value={raw}
            onChange={
              // 手工填写的清单与勾选项保持同一来源。
              (e) => setRaw(e.target.value)
            }
          />
        </Field>
        {invalid && <Notice tone="warning">请核对清单中的主键格式及数量。</Notice>}
        <Entry
          label="每批台数"
          type="number"
          min={1}
          max={200}
          required
          value={batch}
          readOnly={!!deviceId}
          onChange={
            // 单机始终固定为一批一台。
            (e) => setBatch(e.target.value)
          }
        />
        <div className="biz-inset">
          <p>
            去重后 {ids.length} 台 · 每批至多 {batch || "—"} 台
          </p>
          <p className="id-code">{ids.join("、")}</p>
        </div>
        <Notice>将创建任务并逐台核对硬件、心跳和偏好。预览后不会自动放行。</Notice>
      </div>
    </Editor>
  );
}

// 通过 SN 或编号补充目标，翻页后仍保留已选的真实设备主键。
function DevicePicker({ ids, change }: { ids: string[]; change: (value: string) => void }) {
  const { can } = useAccess();
  const [keyword, setKeyword] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [open, setOpen] = useState(false);
  const available = can("device.read");
  const query = useRead(
    ["devices", "pick", keyword, page],
    // 每次仅请求当前候选页的可见字段。
    (signal) => searchDevices({ page, pageSize: 8, keyword: keyword || undefined }, signal),
    available && open,
  );
  if (!available) return null;
  return (
    <div className="biz-section">
      <Button
        onClick={
          // 清单也可以完全手动录入，初始不主动读取设备。
          () => setOpen(!open)
        }
      >
        <Plus />
        {open ? "收起候选设备" : "从设备列表选取"}
      </Button>
      {open && (
        <>
          <div className="id-row">
            <input
              className="id-control flex-1"
              aria-label="候选设备"
              placeholder="SN 或通信编号"
              value={search}
              onChange={
                // 仅点击搜索才发请求。
                (e) => setSearch(e.target.value)
              }
            />
            <Button
              onClick={
                // 切换候选范围，不修改已选设备。
                () => {
                  setPage(1);
                  setKeyword(search.trim());
                }
              }
            >
              查找
            </Button>
          </div>
          <Loading query={query} empty={query.data?.total === 0 && "未找到设备"} />
          <div className="biz-choice-grid">
            {query.data?.items.map(
              // 同名设备仍展示真实主键。
              (item) => (
                <button
                  type="button"
                  key={item.id}
                  className="biz-option"
                  aria-pressed={ids.includes(item.id)}
                  onClick={
                    // 同一设备再次点击即可移除。
                    () => {
                      const selected = new Set(ids);
                      if (!selected.delete(item.id)) selected.add(item.id);
                      change([...selected].join(", "));
                    }
                  }
                >
                  <span>
                    {item.name || item.sn || item.deviceNo}
                    <small>#{item.id}</small>
                  </span>
                  {ids.includes(item.id) && <Check size={14} />}
                </button>
              ),
            )}
          </div>
          <div className="biz-row">
            <Button
              disabled={page <= 1}
              onClick={
                // 保留多选并查看上一页。
                () => setPage(page - 1)
              }
            >
              上一页
            </Button>
            <span>第 {page} 页</span>
            <Button
              disabled={page * 8 >= (query.data?.total ?? 0)}
              onClick={
                // 保留多选并查看下一页。
                () => setPage(page + 1)
              }
            >
              下一页
            </Button>
          </div>
        </>
      )}
    </div>
  );
}

// 批次只依据整份可见目标清单生成，待复核筛选不能缩小放行确认的范围。
interface BatchAction {
  id: string;
  number: number;
  pause: boolean;
  targets: string[];
}

// 只读刷新不会重发批次操作，失效或受限时不再显示过期目标。
function UpgradeDetail({ id, close }: { id: string; close: () => void }) {
  const { can } = useAccess();
  const [view, setView] = useState("all");
  const [batch, setBatch] = useState<BatchAction>();
  const [review, setReview] = useState<api.OtaTargetView>();
  const [watch, setWatch] = useState(false);
  const query = useRead(
    ["ota", "task", id, view],
    // 切换清单时由服务端重新核实可见范围，仅轮询读取操作。
    (signal) => api.getOtaTask({ id, pendingOnly: view === "pending" }, signal),
    true,
    watch ? 10000 : undefined,
  );
  const task = query.data;
  const groups = new Map<string, api.OtaTargetView[]>();
  const items = task?.items ?? [];
  let confirmed = 0,
    failed = 0,
    excluded = 0;
  for (const item of items) {
    const tone = toneOf(item, task?.version);
    if (tone === "confirmed") confirmed++;
    if (tone === "failed") failed++;
    if (tone === "excluded") excluded++;
    const key = item.batchId ?? "";
    const list = groups.get(key) ?? [];
    list.push(item);
    groups.set(key, list);
  }
  const batches = [...groups.entries()].sort(
    // 等待放行的批次按序排列，排除项置于最后。
    (a, b) =>
      (a[0] ? (a[1][0]?.sequenceNo ?? 0) : Infinity) -
      (b[0] ? (b[1][0]?.sequenceNo ?? 0) : Infinity),
  );
  const first = batches.find(
    // 上一批未结束前不能跳批放行。
    ([key, rows]) => key && !["finished", "cancelled"].includes(rows[0]?.batchStatus ?? ""),
  );
  return (
    <Drawer title={`升级任务 #${id}`} onClose={close}>
      <div className="id-stack biz-wide">
        <div className="biz-row">
          <Switcher
            label="目标范围"
            value={view}
            items={[
              ["all", "全部目标"],
              ["pending", "待复核"],
            ]}
            onChange={setView}
          />
          <div className="id-row">
            <Button
              aria-pressed={watch}
              onClick={
                // 仅用户要求时每十秒核对新证据。
                () => setWatch(!watch)
              }
            >
              {watch ? "停止轮询" : "每 10 秒刷新"}
            </Button>
            <Refresh query={query} />
          </div>
        </div>
        <Loading query={query} />
        {task && (
          <>
            <section className="ota-summary">
              <div className="biz-row">
                <h3>目标版本 {task.version}</h3>
                <Badge>{taskLabels[task.status] ?? task.status}</Badge>
              </div>
              <div className="ota-track" aria-hidden>
                {items.map(
                  // 每格一台，确认和传输完成分色展示。
                  (item) => (
                    <i key={item.id} data-state={toneOf(item, task.version)} />
                  ),
                )}
              </div>
              <div className="biz-row">
                <span>本清单 {items.length} 台</span>
                <span>已确认 {confirmed} 台</span>
                <span>异常 {failed} 台</span>
                <span>排除 {excluded} 台</span>
              </div>
            </section>
            {!items.length && <p className="biz-empty">暂无待复核目标</p>}
            {batches.map(
              // 读取操作返回的逐台证据，批次操作只对完整视图显示。
              ([key, rows]) => {
                const head = rows[0];
                if (!head) return null;
                const state = head.batchStatus;
                const pause = state === "running";
                const action = pause ? "暂停" : state === "paused" ? "恢复" : "放行";
                return (
                  <section key={key} className="biz-section">
                    <div className="biz-row">
                      <h3>
                        {key ? `第 ${head.sequenceNo} 批` : "已排除"} · {rows.length} 台
                      </h3>
                      {key && <Badge>{taskLabels[state] ?? state}</Badge>}
                      {key &&
                        view === "all" &&
                        can("firmware.upgrade") &&
                        (pause ||
                          (first?.[0] === key && ["waiting", "paused"].includes(state))) && (
                          <Button
                            variant="primary"
                            onClick={
                              // 明确展示将操作的同一批全部目标。
                              () =>
                                setBatch({
                                  id: key,
                                  number: head.sequenceNo,
                                  pause,
                                  targets: rows.map(
                                    // 以设备主键作为确认依据。
                                    (item) => item.deviceId,
                                  ),
                                })
                            }
                          >
                            {pause ? <Pause /> : <Play />}
                            {action}本批
                          </Button>
                        )}
                    </div>
                    {rows.map(
                      // 不根据整体任务状态推断单机版本。
                      (item) => (
                        <Target
                          key={item.id}
                          item={item}
                          version={task.version}
                          review={can("ota.review") ? setReview : undefined}
                        />
                      ),
                    )}
                  </section>
                );
              },
            )}
          </>
        )}
        {batch && (
          <Editor
            title={batch.pause ? "暂停批次" : "放行批次"}
            submit={batch.pause ? "确认暂停" : "确认放行"}
            danger
            onClose={
              // 一次确认只适用于当前批次。
              () => setBatch(undefined)
            }
            refresh="ota"
            onSave={
              // 避免在打开确认框后放行已变化的目标集合。
              async () => {
                const current = await api.getOtaTask({ id });
                const rows = current.items.filter(
                  // 复查本批目标，状态变化后须重新确认。
                  (item) => item.batchId === batch.id,
                );
                if (
                  rows.length !== batch.targets.length ||
                  rows.some(
                    // 整批设备和执行状态都必须符合原确认范围。
                    (item, i) =>
                      item.deviceId !== batch.targets[i] ||
                      !(batch.pause
                        ? item.batchStatus === "running"
                        : ["waiting", "paused"].includes(item.batchStatus)),
                  )
                )
                  throw new InputError("批次已变化，请返回后刷新并重新确认");
                return batch.pause
                  ? api.pauseOtaBatch({ id: batch.id })
                  : api.releaseOtaBatch({ id: batch.id });
              }
            }
          >
            <Notice tone="warning">
              {batch.pause
                ? "暂停仅阻止后续领取，已在途的设备仍可能完成。"
                : "确认后，本批设备可以领取升级。网关将重新核对整批授权。"}
            </Notice>
            <Line label="版本">{task?.version}</Line>
            <Line label="第几批">{batch.number}</Line>
            <div className="biz-inset">
              第 {batch.number} 批 · 共 {batch.targets.length} 台
              <p className="id-code">{batch.targets.join("、")}</p>
            </div>
          </Editor>
        )}
        {review && (
          <Editor
            title="复核升级结果"
            submit="确认已复核"
            refresh="ota"
            onClose={
              // 复核不会改变原传输和心跳结论。
              () => setReview(undefined)
            }
            onSave={
              // 只更新当前目标的复核标志。
              () => api.reviewOtaTarget({ id: review.id })
            }
          >
            <Target item={review} version={task?.version ?? ""} />
            <Notice>复核后将移出待办，原失败统计和心跳证据保留。</Notice>
          </Editor>
        )}
      </div>
    </Drawer>
  );
}

// 受限账号可能看不到版本原值，仍可使用服务端已判定的结论和后续心跳时间。
// 网关按秒下取整，同秒内由服务端确认先后。时间倒置、传输未满时不接受成功标识。
function toneOf(item: api.OtaTargetView, version?: string) {
  if (item.status === "excluded") return "excluded";
  if (item.status === "failed" || item.confirmation === "mismatch") return "failed";
  if (
    item.status !== "transferred" ||
    item.progress !== 100 ||
    item.transferredAt == null ||
    item.reportedAt == null ||
    item.reportedAt < item.transferredAt
  )
    return "pending";
  if (
    item.reportedVersion !== undefined &&
    version !== undefined &&
    item.reportedVersion !== version
  )
    return "failed";
  return item.confirmation === "confirmed" ? "confirmed" : "pending";
}

// 逐台显示原版本、实际版本、时间及保护期，缺少字段权限不猜测实报值。
function Target({
  item,
  version,
  review,
}: {
  item: api.OtaTargetView;
  version: string;
  review?: (item: api.OtaTargetView) => void;
}) {
  const tone = toneOf(item, version);
  const mismatch = tone === "failed" && item.status === "transferred";
  const transferred = item.status === "transferred" && item.progress === 100;
  const label = mismatch
    ? "版本不匹配"
    : transferred
      ? tone === "confirmed"
        ? "版本已确认"
        : "传输完成，版本待确认"
      : (taskLabels[item.status] ?? item.status);
  const failed = tone === "failed";
  return (
    <article className="ota-target" data-state={tone}>
      <div className="biz-row">
        <b>设备 {item.deviceId}</b>
        <Badge
          tone={
            failed
              ? "danger"
              : tone === "confirmed"
                ? "success"
                : item.status === "excluded"
                  ? "neutral"
                  : "info"
          }
        >
          {label}
        </Badge>
      </div>
      {item.status !== "excluded" && (
        <div className="ota-progress">
          <progress aria-label={`设备 ${item.deviceId} 传输进度`} max={100} value={item.progress} />
          <span>{item.progress}%</span>
        </div>
      )}
      <div className="biz-row biz-caption">
        {item.reason && <span>{reasons[item.reason] ?? item.reason}</span>}
        {item.originalVersion !== undefined && <span>原版 {item.originalVersion}</span>}
        {item.reportedVersion !== undefined && (
          <span>
            实报 {item.reportedVersion} · 目标 {version}
          </span>
        )}
        {item.reportedAt && <span>心跳 {seconds(item.reportedAt)}</span>}
        {item.transferredAt && <span>传输 {seconds(item.transferredAt)}</span>}
        {item.protectedUntil && <span>保护至 {seconds(item.protectedUntil)}</span>}
        {item.reviewedAt && <span>已复核 {seconds(item.reviewedAt)}</span>}
        {(item.status === "failed" || item.confirmation === "mismatch") &&
          !item.reviewedAt &&
          review && (
            <Button
              variant="ghost"
              onClick={
                // 打开确认前不移除待办。
                () => review(item)
              }
            >
              标记复核
              <ChevronRight />
            </Button>
          )}
      </div>
    </article>
  );
}
