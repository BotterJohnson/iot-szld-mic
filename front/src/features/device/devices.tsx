import { useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { Activity, Ban, LayoutGrid, List, Power, RefreshCw, Wifi, WifiOff } from "lucide-react";
import { type FormEvent, useEffect, useRef, useState, useSyncExternalStore } from "react";
import { type DeviceAsset, type DeviceSearchResult, getDevices, searchDevices } from "@/api/device";
import { ApiError, accessKey, session } from "@/api/session";
import { usePaneActive } from "@/components/common/workspace-layer";
import { Button, Feedback, PageHeading, Pagination, SearchInput } from "../identity/ui";
import { beforeRead } from "../shared/data";
import DeviceInspector from "./device-inspector";
import DeviceViews from "./device-views";
import { type ExtraFilters, FleetActions } from "./fleet-actions";
import { connection, readPageSnapshots } from "./page-snapshots";
import "./devices.css";

const totals = [undefined, "disabled", "inactive"] as const;
// 服务端跨页筛选仅接受三个生命周期值。
type Lifecycle = NonNullable<DeviceAsset["status"]> | "";

// 授权变化时重新建立视图和查询，避免旧身份的筛选及选中项残留。
export default function Devices() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot, session.getSnapshot);
  const profile = state.status === "authenticated" ? state.profile : undefined;
  return (
    <Directory
      key={profile ? accessKey(profile) : ""}
      telemetry={!!profile?.permissions.includes("device_telemetry.read")}
    />
  );
}

// 档案与快照分开读取，前者全局分页，后者只汇总当前页。
function Directory({ telemetry: allowed }: { telemetry: boolean }) {
  const active = usePaneActive();
  const client = useQueryClient();
  const [list, setList] = useState(false);
  const [page, setPage] = useState(1);
  const [pageSize, setSize] = useState(12);
  const [text, setText] = useState("");
  const [keyword, setKeyword] = useState("");
  const [status, setStatus] = useState<Lifecycle>("");
  const [extra, setExtra] = useState<ExtraFilters>({});
  const [net, setNet] = useState("");
  const [usage, setUsage] = useState("");
  const [selected, setSelected] = useState<string>();
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const focusAfterClose = useRef(false);
  const devices = useQuery({
    // 未加高级条件时沿用原列表缓存，只有实际筛选时才隔离型号和分组。
    queryKey: [
      "devices",
      "list",
      keyword,
      status,
      page,
      pageSize,
      ...(extra.modelId || extra.groupIds?.length ? [extra] : []),
    ],
    enabled: active,
    // 关键词只按文本传递，翻页或切换条件时取消旧请求。
    queryFn: async ({ signal }): Promise<DeviceSearchResult & { basic?: boolean }> => {
      await beforeRead(signal);
      const query = { keyword: keyword || undefined, page, pageSize };
      try {
        return await searchDevices({ ...query, ...extra, status: status || undefined }, signal);
      } catch (error) {
        // 旧网关未注册搜索路由时保留 D01。拒绝访问、业务错误或带生命周期条件时禁止降级。
        if (
          status ||
          extra.modelId ||
          extra.groupIds?.length ||
          !(error instanceof ApiError) ||
          error.status !== 404 ||
          error.code !== 0 ||
          error.traceId
        )
          throw error;
        const fallback = await getDevices(query, signal);
        return { ...fallback, basic: true };
      }
    },
  });
  const data = devices.isError ? undefined : devices.data;
  const basic = !!data?.basic;
  const telemetry = allowed && !basic;
  // 主列表没有跨页筛选时已经返回总量，避免额外发出同范围的首页查询。
  const allDevices = !keyword && !status && !extra.modelId && !extra.groupIds?.length;
  const stats = useQueries({
    queries: totals.map(
      // 各取一条，仅消费网关授权过滤后的总数。
      (state) => ({
        queryKey: ["devices", "count", state],
        enabled: active && !!data && !basic && (state !== undefined || !allDevices),
        staleTime: 30000,
        // 生命周期计数与当前页查询无关。
        queryFn: async ({ signal }: { signal: AbortSignal }) => {
          await beforeRead(signal);
          return (await searchDevices({ status: state, page: 1, pageSize: 1 }, signal)).total;
        },
      }),
    ),
  });
  const ids =
    data?.items.map(
      // 查询键按本页有权查看的精确主键排列。
      (item) => item.id,
    ) ?? [];
  const batch = useQuery({
    queryKey: ["devices", "snapshots", ids],
    enabled: active && telemetry && ids.length > 0,
    // 当页快照读取受独立动作权限和请求并发上限约束。
    queryFn: async ({ signal }) => {
      await beforeRead(signal);
      return readPageSnapshots(ids, signal);
    },
  });
  const result = telemetry && !batch.isError ? batch.data : undefined;
  const items = (data?.items ?? []).map(
    // 缺少快照时仍允许打开基础档案。
    (item) => ({ ...item, snapshot: result?.snapshots.get(item.id) }),
  );
  const visible = items.filter(
    // 同时应用连接状态和使用状态，未授权的字段不参与筛选。
    (item) =>
      (basic || !net || connection(item.snapshot) === net) &&
      (basic || !usage || item.snapshot?.usageState === usage),
  );
  const index = visible.findIndex(
    // 以稳定主键定位当前抽屉，顺序跟随当前可见列表。
    (item) => item.id === selected,
  );
  const target = visible[index];
  const complete = !!result && !result.failed;
  const hasUsage = items.some(
    // 仅有运行字段授权时才开放使用状态筛选。
    (item) => item.snapshot?.usageState !== undefined,
  );
  const busy =
    devices.isFetching ||
    batch.isFetching ||
    stats.some(
      // 刷新按钮覆盖所有当前查询。
      (q) => q.isFetching,
    );
  const countError = stats.find(
    // 统计错误单独显示，不遮挡可用的设备档案。
    (q, i) => (i !== 0 || !allDevices) && q.isError,
  )?.error;
  // 只有目标移出范围时才关闭，切换工作区标签保留未提交的编辑。
  useEffect(() => {
    if (!target?.id) setOpen(false);
  }, [target?.id]);
  // 切换设备后，工作区默认恢复的是第一台的焦点，关闭后修正到最后查看的设备。
  useEffect(() => {
    if (open || !focusAfterClose.current) return;
    focusAfterClose.current = false;
    if (!active || !selected) return;
    const button = root.current?.querySelector<HTMLButtonElement>(
      `button[data-device-id="${selected}"]`,
    );
    button?.focus({ preventScroll: true });
    if (button && button !== document.activeElement) return;
    button?.scrollIntoView({ block: "nearest" });
  }, [open, active, selected]);
  // 服务端数据缩减后回到最后一个仍存在的页面。
  useEffect(() => {
    if (data && page > 1 && (page - 1) * pageSize >= data.total)
      setPage(Math.max(1, Math.ceil(data.total / pageSize)));
  }, [data, page, pageSize]);
  // 筛选切换后关闭旧抽屉并清除上一页的选中行。
  function clearSelection() {
    setOpen(false);
    setSelected(undefined);
  }
  // 重置本页条件，避免跨页误用已加载的快照。
  function changePage(next: number) {
    clearSelection();
    setNet("");
    setUsage("");
    setPage(next);
  }
  // 改变每页数量后回到第一页。
  function resize(next: number) {
    setSize(next);
    changePage(1);
  }
  // 显式刷新当前工作区数据，不重放写入。
  function refresh() {
    void client.invalidateQueries({ queryKey: ["devices"] });
  }
  // 提交搜索后从第一页重新请求。
  function search(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (text.trim() === keyword && page === 1) refresh();
    setKeyword(text.trim());
    changePage(1);
  }
  // 全局指标切换到对应授权范围，移除其他筛选。
  function globalFilter(value: Lifecycle) {
    setExtra({});
    setText("");
    setKeyword("");
    setStatus(value);
    changePage(1);
  }
  // 只在当前页快照中筛选连接状态。
  function byNet(value: string) {
    clearSelection();
    setNet(value);
  }
  // 只在当前页可读运行字段中筛选。
  function byUsage(value: string) {
    clearSelection();
    setUsage(value);
  }
  // 在同一抽屉中切换目标，避免重复进入和退出动效。
  function select(id: string) {
    setSelected(id);
    setOpen(true);
  }
  // 返回当前设备所在位置。
  function close() {
    focusAfterClose.current = true;
    setOpen(false);
  }
  // 查看本页筛选结果的上一台。
  function previous() {
    const item = visible[index - 1];
    if (item) select(item.id);
  }
  // 查看本页筛选结果的下一台。
  function next() {
    const item = visible[index + 1];
    if (item) select(item.id);
  }
  // 统计只在所有设备的连接状态已返回时显示，失败不折算成离线。
  function connected(value: string) {
    return complete
      ? items.filter(
          // 仅使用网关明确给出的连接判定。
          (item) => connection(item.snapshot) === value,
        ).length
      : undefined;
  }
  const using =
    complete && hasUsage
      ? items.filter(
          // 使用中只统计已下发的运行字段。
          (item) => item.snapshot?.usageState === "using",
        ).length
      : undefined;
  const metrics = [
    {
      label: "全部设备",
      Icon: LayoutGrid,
      count: allDevices ? data?.total : basic ? undefined : stats[0]?.data,
      pressed: allDevices && !net && !usage,
      // 清除全部条件。
      click: () => globalFilter(""),
    },
    {
      label: "在线",
      Icon: Wifi,
      count: connected("online"),
      pressed: net === "online",
      local: true,
      // 再次点击取消本页在线筛选。
      click: () => byNet(net === "online" ? "" : "online"),
    },
    {
      label: "离线",
      Icon: WifiOff,
      count: connected("offline"),
      pressed: net === "offline",
      local: true,
      // 未上报和连接未知均不属于离线。
      click: () => byNet(net === "offline" ? "" : "offline"),
    },
    {
      label: "使用中",
      Icon: Activity,
      count: using,
      pressed: usage === "using",
      local: true,
      // 使用状态可与连接条件组合。
      click: () => byUsage(usage === "using" ? "" : "using"),
    },
    {
      label: "已禁用",
      Icon: Ban,
      count: basic ? undefined : stats[1]?.data,
      pressed: status === "disabled",
      // 跨页查看已禁用设备。
      click: () => globalFilter(status === "disabled" ? "" : "disabled"),
    },
    {
      label: "未激活",
      Icon: Power,
      count: basic ? undefined : stats[2]?.data,
      pressed: status === "inactive",
      // 跨页查看未激活设备。
      click: () => globalFilter(status === "inactive" ? "" : "inactive"),
    },
  ];
  return (
    <div className="id-page devices-directory" ref={root}>
      <div className="id-panel">
        <PageHeading
          title="设备列表"
          actions={
            <>
              {!basic && data && (
                <FleetActions
                  query={{ ...extra, keyword: keyword || undefined, status: status || undefined }}
                  local={!!(net || usage)}
                  onApply={
                    // 更新服务端型号与分组筛选后丢弃原页快照条件。
                    (filters) => {
                      setExtra(filters);
                      changePage(1);
                    }
                  }
                />
              )}
              <fieldset className="id-tabs device-switch" aria-label="展示方式">
                <button
                  type="button"
                  aria-pressed={!list}
                  onClick={
                    // 切回卡片保留当前页和选中设备。
                    () => setList(false)
                  }
                >
                  <LayoutGrid size={15} />
                  卡片视图
                </button>
                <button
                  type="button"
                  aria-pressed={list}
                  onClick={
                    // 密集表格共用同一批档案和快照。
                    () => setList(true)
                  }
                >
                  <List size={16} />
                  列表视图
                </button>
              </fieldset>
            </>
          }
        />
        <div className="device-metrics">
          {metrics.map(
            // 页面内指标明确标注范围，未取得数据时不显示误导性的零值。
            ({ label, Icon, count, local, pressed, click }) => (
              <button
                type="button"
                key={label}
                aria-label={label}
                aria-description={local ? "仅统计和筛选本页可读设备" : "按授权范围跨页查询"}
                aria-pressed={pressed}
                disabled={count === undefined}
                onClick={click}
              >
                <span>
                  <Icon size={16} />
                  {label}
                  {local && <small>本页</small>}
                </span>
                <strong>{count?.toLocaleString("en-US") ?? "—"}</strong>
              </button>
            ),
          )}
        </div>
        <div className="device-summary id-muted" role="status">
          {basic
            ? "当前网关仅支持基础查询，生命周期与设备快照暂不可用。"
            : telemetry
              ? batch.isFetching
                ? "正在读取本页设备快照…"
                : result
                  ? `本页快照更新于 ${new Date(batch.dataUpdatedAt).toLocaleTimeString("zh-CN")}${result.failed ? `，${result.failed} 台读取失败` : ""}`
                  : ""
              : "当前账号无设备快照读取权限"}
          {(net || usage) && ` · 本页匹配 ${visible.length} 台`}
        </div>
        <div className="id-toolbar devices-toolbar">
          <form className="id-row" onSubmit={search}>
            <SearchInput
              placeholder="按 SN 或通信编号搜索"
              maxLength={128}
              autoComplete="off"
              value={text}
              onChange={
                // 输入中不触发网络请求。
                (e) => setText(e.currentTarget.value)
              }
            />
            <Button type="submit">搜索</Button>
            <Button aria-label="刷新设备列表" title="刷新设备列表" busy={busy} onClick={refresh}>
              <RefreshCw aria-hidden />
            </Button>
          </form>
          <div className="id-row device-filters">
            {telemetry && (
              <select
                className="id-control"
                aria-label="连接状态"
                value={net}
                onChange={
                  // 连接筛选不向网关发起全量拉取。
                  (e) => byNet(e.target.value)
                }
              >
                <option value="">本页连接状态</option>
                <option value="online">在线</option>
                <option value="offline">离线</option>
                <option value="unreported">未上报</option>
                <option value="unknown">未知</option>
              </select>
            )}
            <select
              className="id-control"
              aria-label="生命周期"
              disabled={basic}
              value={status}
              onChange={
                // 生命周期按服务端授权过滤后重新计数。
                (e) => {
                  setStatus(e.target.value as Lifecycle);
                  changePage(1);
                }
              }
            >
              <option value="">生命周期</option>
              <option value="enabled">已启用</option>
              <option value="disabled">已禁用</option>
              <option value="inactive">未激活</option>
            </select>
            {(hasUsage || usage) && (
              <select
                className="id-control"
                aria-label="使用状态"
                value={usage}
                onChange={
                  // 运行字段缺失时不视为空闲。
                  (e) => byUsage(e.target.value)
                }
              >
                <option value="">本页使用状态</option>
                <option value="using">使用中</option>
                <option value="idle">空闲</option>
                <option value="unknown">未知</option>
              </select>
            )}
            <Button
              variant="ghost"
              onClick={
                // 一次清除已提交和未提交的条件。
                () => globalFilter("")
              }
            >
              重置
            </Button>
          </div>
        </div>
        <Feedback error={devices.error || countError || batch.error || result?.error} />
        {visible.length ? (
          <DeviceViews items={visible} list={list} selected={selected} onSelect={select} />
        ) : (
          !devices.error && (
            <div className="device-empty" role="status">
              {devices.isFetching || batch.isFetching
                ? "正在读取设备…"
                : net || usage
                  ? "本页无匹配设备，请切换页码或重置筛选。"
                  : keyword || status || extra.modelId || extra.groupIds?.length
                    ? "没有符合条件的设备"
                    : "暂无可查看的设备"}
            </div>
          )
        )}
        <Pagination
          page={page}
          pageSize={pageSize}
          total={data?.total ?? 0}
          unit={net || usage ? "台设备（筛选本页前）" : "台设备"}
          disabled={devices.isFetching}
          onChange={changePage}
          onPageSizeChange={resize}
        />
      </div>
      {open && target && (
        <DeviceInspector
          id={target.id}
          asset={target}
          basic={basic}
          canReadSnapshot={telemetry}
          onClose={close}
          onPrevious={index > 0 ? previous : undefined}
          onNext={index < visible.length - 1 ? next : undefined}
        />
      )}
    </div>
  );
}
