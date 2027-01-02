import {
  Activity,
  AudioLines,
  Boxes,
  Cloud,
  ContactRound,
  Cpu,
  Network,
  PanelsTopLeft,
  Pause,
  Play,
  RadioTower,
  type Server,
} from "lucide-react";
import { useEffect, useState } from "react";
import {
  getPlatformServices,
  type PlatformServiceItem,
  type PlatformServiceList,
} from "@/api/business/observe";
import { time, useAccess, useRead } from "../shared/data";
import { Badge, Button, Loading, Notice, Page, Refresh } from "../shared/ui";
import "./platform.css";
import "./services.css";

const historySize = 30;
const slots = Array.from(
  { length: historySize },
  // 空槽只表示当前视图尚未收集到那么多查询，不代表状态未知。
  (_, index) => historySize - index,
);

const services: Record<string, { name: string; icon: typeof Server }> = {
  gateway: { name: "接口网关", icon: Network },
  identity: { name: "身份服务", icon: ContactRound },
  device: { name: "设备服务", icon: Cpu },
  rhythm: { name: "律动服务", icon: AudioLines },
  platform: { name: "平台服务", icon: PanelsTopLeft },
  integration: { name: "集成服务", icon: Cloud },
};
const labels: Record<string, string> = { up: "正常", down: "异常", unknown: "未知" };

// 节点显示真实的采集状态，服务不可达与样本时间未知分开呈现。
function ServiceNode({
  item,
  selected,
  pick,
}: {
  item: PlatformServiceItem;
  selected: boolean;
  pick: (name: string) => void;
}) {
  const meta = services[item.service];
  const Icon = meta?.icon ?? Boxes;
  const name = meta?.name ?? item.service;
  const state = labels[item.state] ?? "未知";
  return (
    <button
      className="sv-node"
      type="button"
      data-state={item.state}
      aria-label={`${name} · ${state}`}
      aria-pressed={selected}
      onClick={
        // 只切换当前证据面板，不为每个节点发额外请求。
        () => pick(item.service)
      }
    >
      <span className="sv-glyph">
        <Icon size={19} />
      </span>
      <span>
        <b>{name}</b>
        <small>{item.service}</small>
      </span>
      <span className="sv-state">
        <i />
        {state}
      </span>
    </button>
  );
}

// 只显示本次进入页面后实际取得的查询快照，同一时间点只记一次。
function ServiceGraph({ data }: { data: PlatformServiceList }) {
  const [selected, pick] = useState("gateway");
  const [history, record] = useState<PlatformServiceList[]>([]);
  useEffect(
    // 查询历史仅存在当前权限作用域，不推测断档期间的状态。
    () => {
      record(
        // 配合同一时间戳去重，最多保留最近 30 次查询。
        (prev) =>
          prev.at(-1)?.queriedAtMs === data.queriedAtMs
            ? prev
            : [...prev.slice(1 - historySize), data],
      );
    },
    [data],
  );
  const gateway = data.items.find(
    // 网关位于采集图的上游。
    (item) => item.service === "gateway",
  );
  const peers = data.items.filter(
    // 其他五项按服务端给出的顺序排列。
    (item) => item.service !== "gateway",
  );
  const item =
    data.items.find(
      // 刷新后沿用当前服务，缺少目标时选首项。
      (service) => service.service === selected,
    ) ?? data.items[0];
  const up = data.items.filter(
    // 只统计明确成功的采样。
    (row) => row.state === "up",
  ).length;
  const down = data.items.filter(
    // 无样本不能算作采集失败。
    (row) => row.state === "down",
  ).length;
  if (!item) return <div className="biz-empty">当前没有采集目标</div>;
  const age =
    item.sampledAtMs === undefined
      ? undefined
      : Math.floor((data.queriedAtMs - item.sampledAtMs) / 1000);
  return (
    <div className="id-stack sv-dashboard">
      <div className="biz-row">
        <div className="id-row">
          <Badge tone="success">正常 {up}</Badge>
          <Badge tone={down ? "danger" : "neutral"}>异常 {down}</Badge>
          <Badge>未知 {data.items.length - up - down}</Badge>
        </div>
        <span className="biz-caption">查询于 {time(data.queriedAtMs)}</span>
      </div>
      <section className="sv-canvas" aria-label="指标采集拓扑">
        {gateway && (
          <div className="sv-source">
            <ServiceNode item={gateway} selected={item.service === gateway.service} pick={pick} />
          </div>
        )}
        <div className="sv-peers">
          {peers.map(
            // 点击或键盘激活节点即可切换历史。
            (service) => (
              <ServiceNode
                key={service.service}
                item={service}
                selected={item.service === service.service}
                pick={pick}
              />
            ),
          )}
        </div>
      </section>
      <section className="biz-block biz-section">
        <div className="biz-row">
          <div className="id-row">
            <RadioTower size={17} />
            <h3>{services[item.service]?.name ?? item.service} · 采集记录</h3>
          </div>
          <span className="biz-caption">
            {age === undefined || age < 0 || item.state === "unknown"
              ? "暂无可靠样本"
              : `采样距查询 ${age} 秒`}
          </span>
        </div>
        <div className="sv-detail">
          <div>
            <p className="biz-caption">最近采样</p>
            <b>{time(item.sampledAtMs)}</b>
          </div>
          <div>
            <div className="biz-row biz-caption">
              <span>本次查看 · 最近 {history.length} 次查询</span>
              <span>最新</span>
            </div>
            <div className="sv-history">
              {slots.slice(0, historySize - history.length).map(
                // 预留等宽位置，读屏仅播报实际采集的记录。
                (slot) => (
                  <span key={`empty-${slot}`} aria-hidden="true" />
                ),
              )}
              {history.map(
                // 按每次查询快照取对应节点，未知状态采用独立的文字标识。
                (snapshot) => {
                  const state =
                    snapshot.items.find(
                      // 不同响应中的下标可能变化，按服务名匹配。
                      (sample) => sample.service === item.service,
                    )?.state ?? "unknown";
                  const title = `${time(snapshot.queriedAtMs)} · ${labels[state] ?? "未知"}`;
                  return (
                    <span key={snapshot.queriedAtMs} data-state={state} title={title}>
                      <span className="sr-only">{title}</span>
                    </span>
                  );
                },
              )}
            </div>
          </div>
        </div>
      </section>
      <p className="biz-caption">
        状态来自指标端口的采集结果。样本缺失、冲突或超过 90 秒时为未知。业务就绪情况请另行核对。
      </p>
    </div>
  );
}

// 仅在可见工作区轮询指标，失败明确提示并暂停显示旧的状态图。
export function Services() {
  const { scope } = useAccess();
  const [auto, toggle] = useState(true);
  const query = useRead(["platform-services"], getPlatformServices, true, auto ? 30000 : undefined);
  return (
    <Page
      title="服务监控"
      actions={
        <>
          <Button
            aria-pressed={auto}
            onClick={
              // 可随时暂停自动查询，保留手动刷新。
              () => toggle(!auto)
            }
          >
            {auto ? (
              <>
                <Pause />
                暂停刷新
              </>
            ) : (
              <>
                <Play />
                自动刷新
              </>
            )}
          </Button>
          <Refresh query={query} />
        </>
      }
    >
      <div className="id-stack">
        <div className="biz-row">
          <div className="id-row">
            <Activity size={17} />
            <b>指标采集</b>
          </div>
          <span className="biz-caption">{auto ? "每 30 秒刷新" : "已暂停自动刷新"}</span>
        </div>
        <Loading query={query} />
        {query.error != null && (
          <Notice tone="warning">采集源暂不可用，当前服务状态待核对。</Notice>
        )}
        {query.data && <ServiceGraph key={scope} data={query.data} />}
      </div>
    </Page>
  );
}
