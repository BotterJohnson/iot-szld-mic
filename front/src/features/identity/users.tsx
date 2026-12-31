import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { BadgeCheck, ChevronRight, CircleDashed, History, Plus, RefreshCw } from "lucide-react";
import {
  type CSSProperties,
  type FormEvent,
  type KeyboardEvent,
  memo,
  useCallback,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { accessKey, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { readFilters, writeFilters } from "../../layouts/tab-storage";
import { accountAccess } from "../account/access";
import {
  Button,
  ClientSwitch,
  Feedback,
  Notice,
  PageHeading,
  Pagination,
  SearchInput,
  StatusFilter,
  Table,
} from "./ui";
import { MiniOperations } from "./user-insights";
import { listUsers, type UserClient, type UserItem } from "./users-api";
import { maskMobile, UserStatus } from "./users-detail";
import { UserPanel } from "./users-panel";
import { userTone } from "./users-tone";
import "./users-directory.css";

const routes = { web: "/identity/users", mini: "/identity/mini-users" } as const;

// 两端页面通过入口和当前授权隔离，切换账号时卸载旧详情及表单。
export default function Users({ mini = false }: { mini?: boolean }) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const { permissions } = state.profile;
  const { links } = accountAccess(state.profile);
  const client = mini ? "mini" : "web";
  const entry = links.find(
    // 沿用工作区当前授权菜单的标题。
    (link) => link.route === routes[client],
  );
  const alternate = links.some(
    // 同时核对页面菜单与页面动作，不凭读取权限自行添加另一端入口。
    (link) => link.route === routes[mini ? "web" : "mini"],
  );
  return (
    <UserWorkspace
      key={JSON.stringify([mini, accessKey(state.profile)])}
      client={client}
      title={entry?.title}
      switchable={alternate}
      permissions={permissions}
    />
  );
}

// 小程序按设备查看记录不依赖用户目录权限，未获授权时完全不挂载用户查询。
export function UserWorkspace({
  client,
  permissions,
  title = client === "web" ? "用户管理" : "小程序用户",
  switchable = false,
}: {
  client: UserClient;
  permissions: string[];
  title?: string;
  switchable?: boolean;
}) {
  const mini = client === "mini";
  if (mini && !permissions.includes("mini.manage"))
    return <Notice tone="warning">没有管理小程序的权限</Notice>;
  const operations =
    mini && permissions.includes("mini.operations") && permissions.includes("device_scope.read");
  if (!permissions.includes("user.read")) {
    return operations ? (
      <div className="id-page">
        <div className="id-panel">
          <PageHeading title={title} actions={<OperationsEntry />} />
          <p className="id-muted">按设备查看小程序操作</p>
        </div>
      </div>
    ) : (
      <Notice tone="warning">没有查看用户的权限</Notice>
    );
  }
  return (
    <Directory
      client={client}
      permissions={permissions}
      operations={operations}
      title={title}
      switchable={switchable}
    />
  );
}

// 从工具栏直接进入设备查询模式，不预填任何用户编号。
function OperationsEntry() {
  const [opened, setOpened] = useState(false);
  // 只有明确点击后才挂载操作记录。
  function open() {
    setOpened(true);
  }
  // 离开即销毁所选设备及记录。
  function close() {
    setOpened(false);
  }
  return (
    <>
      <Button onClick={open}>
        <History />
        操作记录
      </Button>
      {opened && <MiniOperations onClose={close} />}
    </>
  );
}

// 切换筛选重回首页，打开详情不改变列表或滚动位置。
function Directory({
  client,
  permissions,
  operations,
  title,
  switchable,
}: {
  client: UserClient;
  permissions: string[];
  operations: boolean;
  title: string;
  switchable: boolean;
}) {
  const active = usePaneActive();
  const navigate = useNavigate();
  const queries = useQueryClient();
  const route = routes[client];
  const [initial] = useState(
    // 分开恢复两个入口的普通筛选，不取用其他用户的条件。
    () => readFilters(route),
  );
  const [text, setText] = useState("");
  const [keyword, setKeyword] = useState("");
  const [page, setPage] = useState(initial.page ?? 1);
  const [pageSize, setPageSize] = useState<10 | 20 | 50>(initial.pageSize ?? 20);
  const [enabled, setEnabled] = useState(initial.enabled);
  const [panel, setPanel] = useState<{ key: string; id?: string }>();
  const draftNumber = useRef(0);
  const query = { client, keyword: keyword || undefined, enabled, page, pageSize };
  const queryKey = ["users", query];
  // 防抖期间原表仅维持尺寸，禁用其账号、翻页和刷新，不能阻止用户另开新建表单。
  const pendingSearch = keyword !== text.trim();
  const users = useQuery({
    queryKey,
    enabled: active && !pendingSearch,
    // 短时切回复用当前列表，用户明确刷新标签时仍读取最新数据。
    staleTime: 5_000,
    refetchOnMount: "always",
    // 页码或搜索词变动时只保留最新请求。
    queryFn: ({ signal }) => listUsers(query, signal),
  });
  const storedPage = text.trim() || keyword ? 1 : page;
  // 搜索词可能是手机号，检索内容和对应页码均不跨刷新恢复。
  useEffect(() => {
    writeFilters(route, { enabled, page: storedPage, pageSize });
  }, [route, enabled, storedPage, pageSize]);
  // 合并连续输入，切到后台先停止计时，返回后再按最新值检索。
  useEffect(() => {
    const term = text.trim();
    if (!active || keyword === term) return;
    // 输入停顿后再查询，避免连续按键产生多次翻页。
    const timer = setTimeout(
      () => {
        setPage(1);
        setKeyword(term);
      },
      term ? 240 : 0,
    );
    // 切换搜索词或离开页面时清理未执行的任务。
    return () => clearTimeout(timer);
  }, [active, text, keyword]);
  // 回车和状态切换均按输入框当前内容立即查询。
  function search(event: FormEvent<HTMLFormElement>) {
    // 设备筛选表单通过面板挂载，忽略从其冒泡的提交事件。
    if (event.target !== event.currentTarget) return;
    event.preventDefault();
    close();
    setPage(1);
    setKeyword(text.trim());
  }
  // 状态筛选严格区分全部和已禁用。
  function filter(value: string) {
    close();
    setEnabled(value === "" ? undefined : value === "enabled");
    setPage(1);
    setKeyword(text.trim());
  }
  // 两端使用工作区原有路由，保留各自的列表筛选与编辑状态。
  function switchClient(next: UserClient) {
    if (switchable && client !== next) void navigate({ to: routes[next] });
  }
  // 变更页码时取消当前用户的详情读取，不把旧选择套到下一页。
  function changePage(value: number) {
    close();
    setPage(value);
  }
  // 仅发送已支持的页大小，重新从首屏查询。
  function resize(value: number) {
    if (value !== 10 && value !== 20 && value !== 50) return;
    changePage(1);
    setPageSize(value);
  }
  // 用户主动刷新及成功写入后回查同一页，后台只标记过期。
  function refresh() {
    void queries.invalidateQueries({ queryKey, exact: true });
  }
  // 成功创建后详情仍在右栏，再次新建必须使用新的空表单。
  function create() {
    draftNumber.current++;
    setPanel({ key: `new:${draftNumber.current}` });
  }
  // 新建回执标记正确行，保留当前面板实例和保存反馈。
  function created(id: string) {
    setPanel(
      // 沿用该次新建的实例编号，已关闭的面板不再打开。
      (current) => (current ? { ...current, id } : undefined),
    );
  }
  const select = useCallback(
    // 只按账号编号打开详情，切换标签与输入条件不会改变行点击行为。
    (id: string) => setPanel({ key: id, id }),
    [],
  );
  // 关闭后清除编辑草稿和用户详情。
  function close() {
    setPanel(undefined);
  }
  const data = users.error ? undefined : users.data;
  const selected =
    data?.items.findIndex(
      // 以账号编号匹配服务端当前页，避免刷新或排序后高亮了别的用户。
      (user) => user.id === panel?.id,
    ) ?? -1;
  return (
    <div className="id-page users-directory">
      <div className="id-panel users-table" style={{ "--users-index": selected } as CSSProperties}>
        <PageHeading
          title={title}
          actions={
            <>
              {operations && <OperationsEntry />}
              {permissions.includes("user.create") && (
                <Button variant="primary" onClick={create}>
                  <Plus />
                  新建用户
                </Button>
              )}
            </>
          }
        >
          {switchable && <ClientSwitch client={client} onChange={switchClient} />}
        </PageHeading>
        <form className="id-toolbar" onSubmit={search}>
          <SearchInput
            placeholder="搜索显示名称、用户名或手机号"
            value={text}
            autoComplete="off"
            onChange={
              // 输入即时响应，网络查询独立合并。
              (event) => {
                close();
                setText(event.currentTarget.value);
              }
            }
          />
          <StatusFilter
            label="账号状态"
            value={enabled === undefined ? "" : enabled ? "enabled" : "disabled"}
            onChange={filter}
          >
            <option value="">全部状态</option>
            <option value="enabled">已启用</option>
            <option value="disabled">已禁用</option>
          </StatusFilter>
          <Button
            aria-label="刷新用户列表"
            title="刷新用户列表"
            busy={users.isFetching}
            disabled={pendingSearch}
            onClick={refresh}
          >
            <RefreshCw />
          </Button>
        </form>
        <Feedback error={users.error} />
        <Table
          label={client === "web" ? "Web 用户" : "小程序用户"}
          headers={[
            "显示名称",
            "用户名",
            "手机号",
            "手机验证",
            "账号状态",
            <span key="details" className="sr-only">
              查看资料
            </span>,
          ]}
          loading={users.isFetching || pendingSearch}
          empty={
            users.error
              ? "暂时无法读取用户"
              : keyword || enabled !== undefined
                ? "没有符合条件的用户"
                : "暂无用户"
          }
        >
          {data?.items.map(
            // 只在账号、选中态或检索可用性变化时更新该行。
            (user) => (
              <UserRow
                key={user.id}
                user={user}
                disabled={pendingSearch}
                selected={panel?.id === user.id}
                onSelect={select}
              />
            ),
          )}
        </Table>
        <Pagination
          total={data?.total ?? 0}
          pageSize={pageSize}
          page={page}
          onChange={changePage}
          onPageSizeChange={resize}
          unit="位用户"
          disabled={users.isFetching || pendingSearch}
        />
      </div>
      {panel && (
        <UserPanel
          key={panel.key}
          id={panel.id}
          onCreated={created}
          client={client}
          permissions={permissions}
          onClose={close}
          refresh={refresh}
        />
      )}
    </div>
  );
}

// 每行仅接收本账号的显示信息及其独立选中状态。
interface UserRowProps {
  user: UserItem;
  selected: boolean;
  disabled: boolean;
  onSelect: (id: string) => void;
}

// 已预热的用户列表切换前后台时复用各行，避免重复绘制所有单元格与图标。
const UserRow = memo(function UserRow({ user, selected, disabled, onSelect }: UserRowProps) {
  // 原生账号按钮覆盖整行，鼠标和键盘都能进入同一详情。
  function open() {
    onSelect(user.id);
  }
  // 仅在用户触发方向键时选择相邻行，不预读未选用户资料。
  function move(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
    event.preventDefault();
    const row = event.currentTarget.closest("tr");
    const next = event.key === "ArrowDown" ? row?.nextElementSibling : row?.previousElementSibling;
    const button = next?.querySelector<HTMLButtonElement>(".users-trigger");
    button?.focus();
    button?.click();
  }
  return (
    <tr aria-selected={selected}>
      <td>
        <button
          type="button"
          className="users-trigger"
          disabled={disabled}
          onClick={open}
          onKeyDown={move}
          title={user.displayName}
          aria-pressed={selected}
        >
          <span
            className="users-monogram"
            data-tone={userTone(user.id)}
            data-active={selected}
            aria-hidden="true"
          >
            {Array.from(user.displayName.trim())[0] ?? "?"}
          </span>
          <strong>{user.displayName}</strong>
        </button>
      </td>
      <td>
        <div className="users-login" title={user.username}>
          {user.username || "—"}
        </div>
      </td>
      <td className="whitespace-nowrap">
        <span>{maskMobile(user.mobile)}</span>
      </td>
      <td>
        <span className="users-verified" data-verified={user.mobileVerified}>
          {user.mobile ? (
            user.mobileVerified ? (
              <>
                <BadgeCheck aria-hidden="true" />
                已验证
              </>
            ) : (
              <>
                <CircleDashed aria-hidden="true" />
                未验证
              </>
            )
          ) : (
            "—"
          )}
        </span>
      </td>
      <td>
        <UserStatus enabled={user.enabled} />
      </td>
      <td>
        <ChevronRight className="users-arrow" aria-hidden="true" />
      </td>
    </tr>
  );
});
