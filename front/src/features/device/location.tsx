import {
  CalendarRange,
  ChevronRight,
  LocateFixed,
  MapPin,
  MapPinOff,
  Pencil,
  Plus,
} from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/location";
import { validId } from "@/api/id";
import { field, seconds, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  CheckField,
  Choice,
  Editor,
  Enabled,
  Entry,
  Field,
  InputError,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
  Table,
} from "../shared/ui";
import { LocationDetail } from "./location-detail";
import "./location.css";

// 按北京时间展示共享月限额，不把零预算当作无限制。
export function Policies() {
  const { can } = useAccess();
  const [edit, setEdit] = useState<api.LocationPolicy | null>();
  const f = useFilter();
  const policies = useRead(
    ["location", "policies", f.page, f.pageSize],
    // 每次分页重新读取当月已用次数。
    (signal) => api.listLocationPolicies({ page: f.page, pageSize: f.pageSize }, signal),
  );
  const write = can("location_policy.write");
  return (
    <Page
      title="定位策略"
      actions={
        <>
          <Refresh query={policies} />
          {write && (
            <Button
              variant="primary"
              onClick={
                // 新策略默认不启用。
                () => setEdit(null)
              }
            >
              <Plus />
              新建策略
            </Button>
          )}
        </>
      }
    >
      <div className="biz-tools">
        <CalendarRange size={16} />
        <span className="biz-caption">每月按北京时间结算。手动定位和自动定位共享本月额度。</span>
      </div>
      <Loading query={policies} />
      {policies.data && (
        <>
          <Table
            label="定位策略"
            headers={[
              "策略名称",
              "渠道模式",
              "间隔 / 上限",
              "本月调用次数",
              "总开关",
              ...(write ? ["操作"] : []),
            ]}
            empty="暂无定位策略"
          >
            {policies.data.items.map(
              // 限额小于已用次数时仍保留实际计数。
              (item) => (
                <tr key={item.id}>
                  <td>
                    <b>{item.name}</b>
                    <div className="id-muted">#{item.id}</div>
                  </td>
                  <td>{item.queryMode}</td>
                  <td>
                    {item.intervalDays} / {item.maxIntervalDays} 天
                  </td>
                  <td>
                    <div className="loc-budget" data-full={item.monthlyUsed >= item.monthlyLimit}>
                      <span>
                        {item.monthlyUsed} / {item.monthlyLimit}{" "}
                        {item.monthlyLimit === 0
                          ? "· 不可调用"
                          : item.monthlyLimit <= item.monthlyUsed
                            ? "· 已用完"
                            : ""}
                      </span>
                      <progress value={item.monthlyUsed} max={item.monthlyLimit || 1} />
                    </div>
                  </td>
                  <td>
                    <Enabled value={item.enabled} />
                  </td>
                  {write && (
                    <td>
                      <Button
                        variant="ghost"
                        onClick={
                          // 编辑前展示现有间隔和限额。
                          () => setEdit(item)
                        }
                      >
                        <Pencil />
                        编辑
                      </Button>
                    </td>
                  )}
                </tr>
              ),
            )}
          </Table>
          <Pagination {...f.pagination} total={policies.data.total} />
        </>
      )}
      {write && edit !== undefined && (
        <Editor
          title={edit ? "编辑策略" : "新建策略"}
          onClose={
            // 保存后重新读取原分页。
            () => setEdit(undefined)
          }
          refresh="location"
          onSave={
            // 月限额零值直接提交，不使用逻辑或填补。
            (data) => {
              const input = {
                name: field(data, "name"),
                queryMode: field(data, "mode"),
                intervalDays: Number(data.get("interval")),
                maxIntervalDays: Number(data.get("max")),
                monthlyLimit: Number(data.get("limit")),
                enabled: data.has("enabled"),
              };
              if (input.intervalDays > input.maxIntervalDays)
                throw new InputError("计划间隔不得超过最大间隔");
              return edit
                ? api.updateLocationPolicy({ ...input, id: edit.id })
                : api.createLocationPolicy(input);
            }
          }
        >
          <Entry label="策略名称" name="name" required maxLength={100} defaultValue={edit?.name} />
          <Entry
            label="渠道模式"
            name="mode"
            pattern={"[A-Za-z0-9_\\-]{1,96}"}
            maxLength={96}
            required
            defaultValue={edit?.queryMode}
            hint="使用已配置的渠道标识，不填凭据。"
          />
          <div className="id-grid">
            <Entry
              label="间隔天数"
              type="number"
              min={1}
              max={36500}
              required
              name="interval"
              defaultValue={edit?.intervalDays ?? 1}
            />
            <Entry
              label="最大间隔天数"
              type="number"
              min={1}
              max={36500}
              required
              name="max"
              defaultValue={edit?.maxIntervalDays ?? 7}
            />
          </div>
          <Entry
            label="月限额"
            type="number"
            min={0}
            max={2147483647}
            required
            name="limit"
            defaultValue={edit?.monthlyLimit ?? 0}
            hint="填 0 时停止新调用。"
          />
          <CheckField label="开启自动定位策略" name="enabled" defaultChecked={edit?.enabled} />
          <Notice>自动任务要求总开关和单机开关都已开启；变更将影响所有采用该策略的设备。</Notice>
        </Editor>
      )}
    </Page>
  );
}

// 地图和复核记录共用设备筛选，不向第三方传递坐标。
export function Locations() {
  const [view, setView] = useState("points");
  const f = useFilter();
  const [state, setState] = useState("pending");
  const [selected, select] = useState("");
  const [review, setReview] = useState<api.LocationReview>();
  const { can } = useAccess();
  const input = { deviceId: f.keyword || undefined, page: f.page, pageSize: f.pageSize };
  const valid = !f.keyword || validId(f.keyword);
  const latest = useRead(
    ["location", "latest", input],
    // 允许返回暂无定位的设备。
    (signal) => api.listLatestLocations(input, signal),
    valid && view === "points",
  );
  const reviews = useRead(
    ["location", "reviews", input, state],
    // 按审核状态从服务端重新查询。
    (signal) => api.listLocationReviews({ ...input, status: state || undefined }, signal),
    valid && view === "reviews",
  );
  const query = view === "points" ? latest : reviews;
  const items = latest.data?.items ?? [];
  const active =
    items.find(
      // 页内切换使用持久主键。
      (item) => item.deviceId === selected,
    ) ?? items[0];
  return (
    <Page
      title="定位复核"
      actions={
        <Switcher
          label="位置范围"
          items={[
            ["points", "最新位置"],
            ["reviews", "变更复核"],
          ]}
          value={view}
          onChange={
            // 不同列表拥有独立数据，换视图时回到第一页。
            (next) => {
              setView(next);
              f.reset();
              select("");
            }
          }
        />
      }
    >
      <div className="id-toolbar">
        <SearchBar
          label="设备主键"
          onSearch={
            // 空关键词表示当前角色的可见集合。
            (text) => {
              f.search(text);
              select("");
            }
          }
        >
          {valid && <Refresh query={query} />}
        </SearchBar>
        {view === "reviews" && (
          <select
            className="id-control"
            aria-label="复核状态"
            value={state}
            onChange={
              // 复核后的历史结论仍可查询。
              (e) => {
                setState(e.target.value);
                f.reset();
              }
            }
          >
            <option value="">全部状态</option>
            <option value="pending">待复核</option>
            <option value="moved">已迁移</option>
            <option value="unchanged">未迁移</option>
          </select>
        )}
      </div>
      {!valid ? (
        <Notice tone="warning">请输入有效的设备主键。</Notice>
      ) : (
        <>
          <Loading query={query} empty={query.data?.items.length === 0 && "暂无匹配记录"} />
          {view === "points" && active && (
            <div className="biz-split">
              <div className="biz-rail">
                {items.map(
                  // 有无坐标都保留可进入的设备。
                  (item) => (
                    <button
                      type="button"
                      className="biz-option"
                      key={item.deviceId}
                      aria-label={`设备 ${item.deviceId}`}
                      aria-pressed={active.deviceId === item.deviceId}
                      onClick={
                        // 同步切换坐标和任务证据。
                        () => select(item.deviceId)
                      }
                    >
                      {item.point ? <MapPin size={16} /> : <MapPinOff size={16} />}
                      <span>
                        <strong>设备 {item.deviceId}</strong>
                        <small>
                          {item.point ? item.point.city || item.point.coordinateSystem : "暂无定位"}
                        </small>
                      </span>
                      <ChevronRight size={14} />
                    </button>
                  ),
                )}
              </div>
              <div className="id-stack">
                <CoordinateGrid active={active} items={items} select={select} />
                <LocationDetail key={active.deviceId} id={active.deviceId} />
              </div>
            </div>
          )}
          {view === "reviews" && (
            <div className="biz-section">
              {reviews.data?.items.map(
                // 距离和结论使用网关统一坐标系的计算结果，不自行推断迁移。
                (item) => (
                  <article className="biz-block biz-section" key={item.id}>
                    <div className="biz-row">
                      <h3>
                        设备 {item.deviceId} · 变化 {item.distanceM.toFixed(1)} 米
                      </h3>
                      <Badge tone={item.status === "pending" ? "warning" : "neutral"}>
                        {item.status === "pending"
                          ? "待复核"
                          : item.status === "moved"
                            ? "已迁移"
                            : "未迁移"}
                      </Badge>
                    </div>
                    <div className="id-grid">
                      <Point label="上次" point={item.previous} />
                      <Point label="本次" point={item.current} />
                    </div>
                    {item.reviewedAt && (
                      <small>
                        {seconds(item.reviewedAt)} · {item.note}
                      </small>
                    )}
                    {item.status === "pending" && can("location.review") && (
                      <Button
                        onClick={
                          // 只有人工提交会改变结论。
                          () => setReview(item)
                        }
                      >
                        复核位置
                      </Button>
                    )}
                  </article>
                ),
              )}
            </div>
          )}
          {query.data && <Pagination {...f.pagination} total={query.data.total} />}
        </>
      )}
      {review && (
        <Editor
          title="复核位置"
          description={`设备 #${review.deviceId} · ${review.distanceM.toFixed(1)} 米`}
          refresh="location"
          onClose={
            // 结论确认后不可重复修改。
            () => setReview(undefined)
          }
          submit="确认结论"
          onSave={
            // 只登记结论，不直接修改设备归属。
            (data) =>
              api.decideLocationReview({
                id: review.id,
                status: field(data, "status"),
                note: field(data, "note"),
              })
          }
        >
          <Point label="原位置" point={review.previous} />
          <Point label="新位置" point={review.current} />
          <Choice
            label="现场核对结论"
            name="status"
            required
            items={[
              ["", "请选择"],
              ["moved", "确认迁移"],
              ["unchanged", "位置未变"],
            ]}
          />
          <Field label="备注">
            <textarea name="note" maxLength={500} />
          </Field>
          <Notice tone="warning">提交后不可改写，不会自动修改站点或归属。</Notice>
        </Editor>
      )}
    </Page>
  );
}

// 始终展示原始坐标系、精度和实际定位时间。
function Point({ label, point }: { label: string; point: api.LocationPoint }) {
  return (
    <div className="biz-inset">
      <div className="biz-row">
        <b>{label}</b>
        <span className="id-muted">{seconds(point.locatedAt)}</span>
      </div>
      <p>
        {[point.province, point.city, point.district, point.address].filter(Boolean).join(" ") ||
          "未提供地址"}
      </p>
      <p className="id-code">
        {point.coordinateSystem} · {point.longitude}, {point.latitude} · ±{point.accuracyM} 米
      </p>
    </div>
  );
}

// 只绘制本页同坐标系的相对位置，范围来自真实点集，不加载未经授权的底图。
function CoordinateGrid({
  active,
  items,
  select,
}: {
  active: api.LocationLatest;
  items: api.LocationLatest[];
  select: (id: string) => void;
}) {
  const point = active.point;
  const [zoom, setZoom] = useState(1);
  if (!point)
    return (
      <div className="loc-grid loc-blank">
        <MapPinOff />
        <strong>设备 {active.deviceId} 暂无定位</strong>
        <p>可核对任务、计划与策略。</p>
      </div>
    );
  const peers = items.filter(
    // 不直接叠加不同坐标系的点。
    (item) => item.point?.coordinateSystem === point.coordinateSystem,
  );
  const longitudes: number[] = [],
    latitudes: number[] = [];
  for (const item of peers)
    if (item.point) {
      longitudes.push(item.point.longitude);
      latitudes.push(item.point.latitude);
    }
  const low = Math.min(...longitudes),
    high = Math.max(...longitudes),
    bottom = Math.min(...latitudes),
    top = Math.max(...latitudes);
  const dx = Math.max(0.001, high - low) / zoom,
    dy = Math.max(0.001, top - bottom) / zoom;
  const cx = zoom === 1 ? (low + high) / 2 : point.longitude,
    cy = zoom === 1 ? (bottom + top) / 2 : point.latitude;
  return (
    <section className="biz-section">
      <div className="loc-grid">
        <div className="loc-heading">
          <b>
            <LocateFixed size={16} />
            {point.coordinateSystem} · 本页 {peers.length} 台
          </b>
          <button
            type="button"
            onClick={
              // 放大时围绕选中项重新定位。
              () => setZoom(zoom === 1 ? 3 : 1)
            }
          >
            {zoom === 1 ? "聚焦位置" : "显示全部"}
          </button>
        </div>
        <div className="loc-plot">
          {peers.map(
            // 归一化经纬度投影仅用于相对位置，方向北上东右。
            (item) => {
              if (!item.point) return null;
              const x = 50 + (85 * (item.point.longitude - cx)) / dx,
                y = 50 - (80 * (item.point.latitude - cy)) / dy;
              if (x < 0 || x > 100 || y < 0 || y > 100) return null;
              const chosen = item.deviceId === active.deviceId;
              return (
                <button
                  key={item.deviceId}
                  className="loc-pin"
                  aria-label={`定位点 ${item.deviceId}`}
                  aria-pressed={chosen}
                  type="button"
                  style={{ left: `${x}%`, top: `${y}%` }}
                  onClick={
                    // 点位和左侧列表使用相同设备主键。
                    () => select(item.deviceId)
                  }
                >
                  <i />
                  <span>#{item.deviceId}</span>
                </button>
              );
            },
          )}
        </div>
        <div className="loc-guide">
          <span>经纬度示意 · 无底图</span>
          <span>↑ 北</span>
        </div>
      </div>
      <Point point={point} label={`设备 ${active.deviceId}`} />
    </section>
  );
}
