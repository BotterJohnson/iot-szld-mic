import { ArrowLeft, ChevronLeft, ChevronRight, Cpu, RefreshCw } from "lucide-react";
import { type ReactNode, useEffect, useRef } from "react";
import {
  type DeviceAsset,
  type DeviceConnectivity,
  type DeviceDetail,
  type DeviceSnapshot,
  type DeviceStatus,
  type DeviceUsageState,
  getDevice,
  getDeviceSnapshot,
} from "@/api/device";
import { ApiError } from "@/api/session";
import { Button, Drawer, Feedback, Notice } from "../identity/ui";
import { useRead } from "../shared/data";
import { DeviceActions } from "./device-actions";
import "./device-inspector.css";

const timeFormat = new Intl.DateTimeFormat("zh-CN", {
  dateStyle: "medium",
  timeStyle: "medium",
});

const connectivityLabels: Record<DeviceConnectivity, string> = {
  online: "在线",
  offline: "离线",
  unknown: "未知",
};
const lifecycleLabels: Record<DeviceStatus, string> = {
  inactive: "未激活",
  enabled: "已启用",
  disabled: "已禁用",
};
const usageLabels: Record<DeviceUsageState, string> = {
  using: "使用中",
  idle: "空闲",
  unknown: "未知",
};

// 档案来自授权后的列表，设备快照需要独立的读取权限。
interface DeviceInspectorProps {
  id: string;
  asset?: DeviceAsset;
  canReadSnapshot?: boolean;
  basic?: boolean;
  onClose: () => void;
  onPrevious?: () => void;
  onNext?: () => void;
}

// 在工作区上方打开抽屉，切换设备保留面板与焦点，仅更换按主键隔离的查询。
export default function DeviceInspector({
  id,
  asset,
  canReadSnapshot = false,
  basic = false,
  onClose,
  onPrevious,
  onNext,
}: DeviceInspectorProps) {
  const body = useRef<HTMLDivElement>(null);
  const info = useRead(
    ["devices", "detail", id],
    // 切换主键或关闭时取消失去订阅的详情请求。
    (signal) => getDevice(id, signal),
  );
  const snapshot = useRead(
    ["devices", "snapshot", id],
    // 打开详情时核对单台设备最新快照，切换后取消旧请求。
    (signal) => getDeviceSnapshot(id, signal),
    canReadSnapshot,
  );

  // 只在当前抽屉内响应方向键，保留浏览器快捷键和后续表单编辑行为。
  useEffect(() => {
    // 按键仅在抽屉仍可操作且相邻设备存在时消费。
    function navigate(event: KeyboardEvent) {
      const target = event.target;
      const dialog = body.current?.closest("dialog");
      if (
        !dialog ||
        !(target instanceof Element) ||
        !dialog.contains(target) ||
        target.closest("[inert], [hidden], input, select, textarea, [contenteditable]") ||
        event.defaultPrevented ||
        event.isComposing ||
        event.altKey ||
        event.ctrlKey ||
        event.metaKey ||
        event.shiftKey
      )
        return;
      const select =
        event.key === "ArrowLeft" ? onPrevious : event.key === "ArrowRight" ? onNext : undefined;
      if (!select) return;
      event.preventDefault();
      select();
    }
    document.addEventListener("keydown", navigate);
    // 抽屉销毁后清理导航监听。
    return () => document.removeEventListener("keydown", navigate);
  }, [onPrevious, onNext]);

  // 每台设备从抽屉顶部阅读，关闭时由工作区恢复列表焦点。
  // biome-ignore lint/correctness/useExhaustiveDependencies: 设备变化时重置同一抽屉的阅读位置。
  useEffect(() => {
    body.current?.parentElement?.scrollTo(0, 0);
  }, [id]);

  // 详情失败后重新核验当前设备范围。
  function reloadDetail() {
    void info.refetch();
  }

  // 更新当前设备的遥测证据，失败时展示错误和追踪号。
  function reloadSnapshot() {
    void snapshot.refetch();
  }

  const navigation = (
    <div className="device-inspector-navigation">
      <div className="device-inspector-neighbors">
        <Button aria-disabled={!onPrevious} aria-keyshortcuts="ArrowLeft" onClick={onPrevious}>
          <ChevronLeft aria-hidden="true" />
          上一台
        </Button>
        <Button aria-disabled={!onNext} aria-keyshortcuts="ArrowRight" onClick={onNext}>
          下一台
          <ChevronRight aria-hidden="true" />
        </Button>
      </div>
      <Button variant="ghost" onClick={onClose}>
        <ArrowLeft aria-hidden="true" />
        返回列表
      </Button>
    </div>
  );

  return (
    <Drawer title="设备详情" onClose={onClose} footer={navigation}>
      <div className="device-inspector-content" ref={body}>
        {info.error ? (
          <div className="id-stack">
            <DeviceDetailError error={info.error} />
            <Button onClick={reloadDetail} busy={info.isFetching}>
              重新读取
            </Button>
          </div>
        ) : !info.data ? (
          <p className="device-inspector-reading" role="status">
            正在读取设备详情…
          </p>
        ) : (
          <>
            <DeviceDetails
              device={info.data}
              asset={asset?.id === id ? asset : undefined}
              snapshot={
                canReadSnapshot && !snapshot.error && !snapshot.isFetching
                  ? snapshot.data
                  : undefined
              }
            />
            {!basic && asset?.id === id && <DeviceActions key={id} asset={asset} />}
            {canReadSnapshot && (
              <div className="device-inspector-sync">
                {snapshot.error && <Feedback error={snapshot.error} />}
                {snapshot.isFetching && (
                  <p className="device-inspector-reading" role="status">
                    正在读取设备快照…
                  </p>
                )}
                <Button onClick={reloadSnapshot} busy={snapshot.isFetching}>
                  <RefreshCw aria-hidden="true" />
                  刷新快照
                </Button>
              </div>
            )}
          </>
        )}
      </div>
    </Drawer>
  );
}

// 网关以同一状态表示无设备范围和目标不存在，保留追踪号供排查。
function DeviceDetailError({ error }: { error: unknown }) {
  if (!(error instanceof ApiError) || error.status !== 404) return <Feedback error={error} />;
  return (
    <Notice tone="danger">
      设备不可查看，请刷新列表后核对。
      {error.traceId && <small>追踪号 {error.traceId}</small>}
    </Notice>
  );
}

// 详情和快照分别裁剪字段，档案只接受当前设备的已授权列表数据。
interface DeviceDetailsProps {
  device: DeviceDetail;
  asset?: DeviceAsset;
  snapshot?: DeviceSnapshot;
}

// 展示网关给出的证据和标识，缺键时隐藏字段，获准但未上报的详情值保留空态。
export function DeviceDetails({ device, asset, snapshot }: DeviceDetailsProps) {
  const { id, name, sn, deviceNo, lastHeartbeatAt, firmwareVersion } = device;
  const connection = snapshot?.connectivity;
  const lifecycle = asset?.status;
  const usage = snapshot?.usageState;
  const heartbeat =
    snapshot?.lastHeartbeatAtMs ??
    (lastHeartbeatAt == null ? lastHeartbeatAt : lastHeartbeatAt * 1000);
  const firmware = snapshot?.firmwareVersion ?? firmwareVersion;

  return (
    <>
      <div className="device-inspector-hero">
        <span className="device-inspector-symbol" aria-hidden="true">
          <Cpu />
        </span>
        <div className="device-inspector-identity">
          <h3>{deviceNo || name || `设备 ${id}`}</h3>
          {deviceNo && name && <p>{name}</p>}
          {sn !== undefined && <p className="id-code">SN {sn}</p>}
        </div>
      </div>
      {snapshot?.reported === false && <p className="device-inspector-reading">未收到设备上报</p>}
      <dl className="device-inspector-fields">
        <DetailField
          label="连接状态"
          value={
            connection === undefined ? undefined : (
              <span className="device-inspector-status" data-connection={connection}>
                {connectivityLabels[connection]}
              </span>
            )
          }
        />
        <DetailField
          label="生命周期"
          value={lifecycle === undefined ? undefined : lifecycleLabels[lifecycle]}
        />
        <DetailField
          label="使用状态"
          value={usage === undefined ? undefined : usageLabels[usage]}
        />
        <DetailField
          label="最近心跳"
          value={
            heartbeat === undefined ? undefined : heartbeat === null ? (
              "未上报"
            ) : (
              <DeviceTime milliseconds={heartbeat} />
            )
          }
        />
        <DetailField label="固件版本" value={firmware === null ? "未上报" : firmware} code />
        <DetailField label="实报硬件码" value={snapshot?.hardwareCode} code />
        <DetailField
          label="最近上报"
          value={
            snapshot?.lastReportedAtMs === undefined ? undefined : (
              <DeviceTime milliseconds={snapshot.lastReportedAtMs} />
            )
          }
        />
        <DetailField
          label="运行状态更新时间"
          value={
            snapshot?.stateEventAtMs === undefined ? undefined : (
              <DeviceTime milliseconds={snapshot.stateEventAtMs} />
            )
          }
        />
        <DetailField label="原始运行状态" value={snapshot?.rawRunStatus} />
        <DetailField label="模式值" value={snapshot?.modeValue} />
        <DetailField label="频率（Hz）" value={snapshot?.frequencyHz} />
        <DetailField label="上报时长（秒）" value={snapshot?.reportedSeconds} />
        <DetailField label="灯光值" value={snapshot?.light} />
        <DetailField label="声音值" value={snapshot?.sound} />
        <DetailField label="设备型号 ID" value={asset?.modelId} code />
        <DetailField label="客户端类型" value={asset?.clientType} />
        <DetailField label="语言代码" value={asset?.languageCode} />
        <DetailField label="蓝牙 MAC" value={asset?.bluetoothMac} code />
        <DetailField label="传感器 MAC" value={asset?.sensorMac} code />
        <DetailField label="ICCID" value={asset?.iccid} code />
        <DetailField label="设备 ID" value={id} code />
      </dl>
    </>
  );
}

// 字段缺失时省略整行，数字零与明确的空态仍可显示。
function DetailField({ label, value, code }: { label: string; value: ReactNode; code?: boolean }) {
  if (value === undefined) return null;
  return (
    <div>
      <dt>{label}</dt>
      <dd className={code ? "id-code" : undefined}>{value}</dd>
    </div>
  );
}

// 按本地时区展示设备事件，日期超出浏览器范围时保留原始毫秒值。
function DeviceTime({ milliseconds }: { milliseconds: number }) {
  const timestamp = new Date(milliseconds);
  if (Number.isNaN(timestamp.getTime())) return <>{milliseconds}（Unix 毫秒）</>;
  return <time dateTime={timestamp.toISOString()}>{timeFormat.format(timestamp)}</time>;
}
