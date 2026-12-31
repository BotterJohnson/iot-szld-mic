import { ChevronRight, Cpu } from "lucide-react";
import type { MouseEvent, ReactNode } from "react";
import type { DeviceAsset, DeviceSnapshot } from "@/api/device";
import "./device-views.css";

// 资产与该设备获准读取的实时快照使用同一个稳定主键。
type DeviceViewItem = DeviceAsset & { snapshot?: DeviceSnapshot };

// 两种视图共用选择状态，并返回触发按钮以恢复焦点。
interface DeviceViewsProps {
  items: DeviceViewItem[];
  list: boolean;
  selected?: string;
  onSelect: (id: string, button: HTMLButtonElement) => void;
}

// 通过文字和色调共同区分状态。
type StatusLabel = readonly [text: string, tone: "green" | "red" | "amber" | "violet" | "muted"];

const connectivityLabels = new Map<string, StatusLabel>([
  ["online", ["在线", "green"]],
  ["offline", ["离线", "red"]],
]);
const lifecycleLabels = new Map<string, StatusLabel>([
  ["inactive", ["未激活", "amber"]],
  ["enabled", ["已启用", "green"]],
  ["disabled", ["已禁用", "red"]],
]);
const usageLabels = new Map<string, StatusLabel>([
  ["using", ["使用中", "violet"]],
  ["idle", ["空闲", "muted"]],
]);
const unknownStatus: StatusLabel = ["未知", "muted"];
const unreportedStatus: StatusLabel = ["未上报", "muted"];
const heartbeatFormat = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

const columns = [
  ["name", "设备名称"],
  ["sn", "SN"],
  ["connectivity", "连接状态"],
  ["usage", "使用状态"],
  ["firmware", "固件版本"],
  ["hardware", "硬件码"],
  ["lifecycle", "生命周期"],
  ["heartbeat", "最近心跳"],
] as const;

const cardMetrics = [
  ["firmware", "固件版本"],
  ["hardware", "硬件码"],
  ["usage", "使用状态"],
] as const;

// 渲染状态文字和圆点，连接状态额外使用底色强调。
function DeviceViewStatus({ label, badge = false }: { label: StatusLabel; badge?: boolean }) {
  const [text, tone] = label;
  return (
    <span
      className={badge ? "device-view-status device-view-badge" : "device-view-status"}
      data-tone={tone}
    >
      {text}
    </span>
  );
}

// 使用浏览器时区展示毫秒时间，超出日期范围时保留原始值。
function DeviceViewHeartbeat({ milliseconds }: { milliseconds: number }) {
  const value = new Date(milliseconds);
  if (Number.isNaN(value.getTime())) return <>{milliseconds} 毫秒</>;
  const text = heartbeatFormat.format(value);
  return (
    <time dateTime={value.toISOString()} title={text}>
      {text}
    </time>
  );
}

// 优先使用通信编号，缺失时依序使用名称、SN 或设备 ID。
function deviceTitle(device: DeviceViewItem) {
  return device.deviceNo || device.name || device.sn || `设备 ${device.id}`;
}

// 仅从实际下发的资产和快照字段构建展示值。
function deviceFields(device: DeviceViewItem) {
  const snapshot = device.snapshot;
  const usage = snapshot?.usageState
    ? (usageLabels.get(snapshot.usageState) ?? unknownStatus)
    : undefined;
  const network = snapshot
    ? snapshot.reported
      ? (connectivityLabels.get(snapshot.connectivity) ?? unknownStatus)
      : unreportedStatus
    : undefined;

  return {
    name: device.deviceNo ? device.name || undefined : undefined,
    sn: device.sn ? <code title={device.sn}>{device.sn}</code> : undefined,
    connectivity: network && <DeviceViewStatus label={network} badge />,
    usage: usage && <span data-tone={usage[1]}>{usage[0]}</span>,
    firmware: snapshot?.firmwareVersion || undefined,
    hardware: snapshot?.hardwareCode || undefined,
    lifecycle: device.status && (
      <DeviceViewStatus label={lifecycleLabels.get(device.status) ?? unknownStatus} />
    ),
    heartbeat:
      snapshot?.lastHeartbeatAtMs !== undefined ? (
        <DeviceViewHeartbeat milliseconds={snapshot.lastHeartbeatAtMs} />
      ) : undefined,
  } satisfies Record<(typeof columns)[number][0], ReactNode>;
}

// 以原生按钮提供卡片或整行入口，支持鼠标和键盘操作。
function DeviceEntry({
  device,
  selected,
  onSelect,
  list,
  children,
}: {
  device: DeviceViewItem;
  selected: boolean;
  onSelect: DeviceViewsProps["onSelect"];
  list?: boolean;
  children: ReactNode;
}) {
  // 将当前按钮交给详情容器，关闭时恢复键盘焦点。
  function open(event: MouseEvent<HTMLButtonElement>) {
    onSelect(device.id, event.currentTarget);
  }

  return (
    <button
      type="button"
      className={list ? "device-view-row-button" : "device-view-card"}
      data-device-id={device.id}
      aria-pressed={selected}
      aria-label={`查看设备 ${deviceTitle(device)}`}
      onClick={open}
    >
      {children}
    </button>
  );
}

// 卡片按预览排布标识、连接状态、快照字段和生命周期。
function DeviceCard({
  device,
  selected,
  onSelect,
}: {
  device: DeviceViewItem;
  selected: boolean;
  onSelect: DeviceViewsProps["onSelect"];
}) {
  const title = deviceTitle(device);
  const fields = deviceFields(device);
  const metrics = cardMetrics.filter(
    // 缺少权限的指标不占用格子，其余指标随卡片宽度展开。
    ([key]) => fields[key] !== undefined,
  );

  return (
    <DeviceEntry device={device} selected={selected} onSelect={onSelect}>
      <span className="device-view-top">
        <span className="device-view-ident">
          <span className="device-view-symbol" aria-hidden="true">
            <Cpu />
          </span>
          <strong title={title}>{title}</strong>
        </span>
        {fields.connectivity}
      </span>
      {fields.name && (
        <span className="device-view-name" title={fields.name}>
          {fields.name}
        </span>
      )}
      {fields.sn && (
        <span className="device-view-serial">
          <small>SN</small>
          {fields.sn}
        </span>
      )}
      {metrics.length > 0 && (
        <span className="device-view-metrics">
          {metrics.map(
            // 仅显示网关实际下发的快照指标。
            ([key, label]) => (
              <span className="device-view-datum" key={key}>
                <small>{label}</small>
                <b>{fields[key]}</b>
              </span>
            ),
          )}
        </span>
      )}
      <span className="device-view-bottom">
        {fields.lifecycle}
        {fields.heartbeat && (
          <span className="device-view-beat">
            最近心跳 <span aria-hidden="true">·</span> {fields.heartbeat}
          </span>
        )}
        <ChevronRight className="device-view-arrow" aria-hidden="true" />
      </span>
    </DeviceEntry>
  );
}

// 保持表格行列对齐，整页未下发的字段不生成表头。
function DeviceTable({ items, selected, onSelect }: Omit<DeviceViewsProps, "list">) {
  const rows = items.map(
    // 从当前页已下发的数据整理每行可展示字段。
    (device) => ({ device, fields: deviceFields(device) }),
  );
  const visibleColumns = columns.filter(
    // 整页都没有数据时省去该列。
    ([key]) =>
      rows.some(
        // 任何一行有内容即可保留该列。
        ({ fields }) => Boolean(fields[key]),
      ),
  );
  const hasNumberForAll =
    items.length > 0 &&
    items.every(
      // 部分设备只有名称或 SN 时使用通用列名。
      (device) => Boolean(device.deviceNo),
    );

  return (
    <div className="device-view-table-wrap">
      <table className="device-view-table" aria-label="设备列表">
        <thead>
          <tr>
            <th scope="col">{hasNumberForAll ? "通信编号" : "设备"}</th>
            {visibleColumns.map(
              // 表头遵循固定字段顺序。
              ([key, label]) => (
                <th scope="col" key={key}>
                  {label}
                </th>
              ),
            )}
            <th scope="col" aria-label="查看详情" />
          </tr>
        </thead>
        <tbody>
          {rows.map(
            // 选中背景和按键状态均通过设备主键匹配。
            ({ device, fields }) => (
              <tr key={device.id} data-selected={selected === device.id}>
                <td>
                  <DeviceEntry
                    device={device}
                    selected={selected === device.id}
                    onSelect={onSelect}
                    list
                  >
                    <span title={deviceTitle(device)}>{deviceTitle(device)}</span>
                  </DeviceEntry>
                </td>
                {visibleColumns.map(
                  // 当前行无该字段时保留空单元格。
                  ([key]) => (
                    <td key={key}>{fields[key]}</td>
                  ),
                )}
                <td className="device-view-table-arrow">
                  <ChevronRight className="device-view-arrow" aria-hidden="true" />
                </td>
              </tr>
            ),
          )}
        </tbody>
      </table>
    </div>
  );
}

// 在同一页结果上切换表格与卡片，保留设备标识和选择语义。
export default function DeviceViews({ items, list, selected, onSelect }: DeviceViewsProps) {
  if (list) return <DeviceTable items={items} selected={selected} onSelect={onSelect} />;

  return (
    <div className="device-view-grid">
      {items.map(
        // 以设备主键匹配卡片选中状态。
        (device) => (
          <DeviceCard
            key={device.id}
            device={device}
            selected={selected === device.id}
            onSelect={onSelect}
          />
        ),
      )}
    </div>
  );
}
