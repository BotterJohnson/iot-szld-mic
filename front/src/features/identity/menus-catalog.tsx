import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Pencil, Plus, RefreshCw, ShieldCheck } from "lucide-react";
import {
  type ComponentType,
  type FormEvent,
  type ReactNode,
  useEffect,
  useState,
  useSyncExternalStore,
} from "react";
import { accessKey, type Profile, session } from "../../api/session";
import { usePaneActive, usePaneTitle } from "../../components/common/workspace-layer";
import { useTabForm } from "../../layouts/tab-guard";
import { readFilters, type TabFilters, writeFilters } from "../../layouts/tab-storage";
import {
  type Client,
  type Menu,
  type Permission,
  setMenuStatus,
  setPermissionStatus,
} from "./menus-api";
import { MenuPermissions } from "./role-access";
import {
  Badge,
  Button,
  ClientSwitch,
  Drawer,
  Feedback,
  Notice,
  PageHeading,
  SearchInput,
  StatusFilter,
  Table,
} from "./ui";
import "./menus-catalog.css";

// 两个字典都返回完整单端列表，只有页面允许配置所需动作。
type Entry = Menu | Permission;

// 面板打开后锁定入口和记录，避免后台刷新悄悄改变操作目标。
type Panel<T extends Entry> =
  { kind: "create"; item?: undefined } | { kind: "edit" | "status" | "requirements"; item: T };

// 卡片只接收已筛选的记录，操作入口统一由字典的权限校验提供。
export interface CatalogCardsProps<T extends Entry> {
  client: Client;
  filter: string;
  rows: T[];
  loading: boolean;
  empty: string;
  selectedId?: string;
  actions: (item: T) => ReactNode;
}

// 两个字典共享查询、反馈与确认流程，页面选择表格或卡片并定义写入契约。
type CatalogProps<T extends Entry> = {
  resource: "menu" | "permission";
  title: string;
  label: string;
  placeholder: string;
  load: (client: Client, signal: AbortSignal) => Promise<T[]>;
  matches: (item: T, keyword: string) => boolean;
  Fields: ComponentType<{ items: T[]; item?: T }>;
  save: (client: Client, form: FormData, item?: T) => Promise<{ id: string }> | string;
} & (
  | { Cards: ComponentType<CatalogCardsProps<T>>; headers?: never; cells?: never }
  | { Cards?: never; headers: string[]; cells: (item: T, filtered: boolean) => ReactNode }
);

// 每个按钮由独立的动作权限控制，绑定面板内部另验保存权限。
export function CatalogActions<T extends Entry>({
  item,
  permissions,
  open,
}: {
  item: T;
  permissions: string[];
  open: (panel: Panel<T>) => void;
}) {
  const resource = "kind" in item ? "menu" : "permission";
  const canSetStatus = permissions.includes(`${resource}.status`);
  const operation = item.enabled ? "停用" : "启用";
  // 仅打开确认抽屉，收到写入回执并刷新后才显示新状态。
  function confirmStatus() {
    open({ kind: "status", item });
  }
  const edit = permissions.includes(`${resource}.update`) && (
    <Button
      className={resource === "permission" ? "permission-edit" : undefined}
      variant="ghost"
      onClick={
        // 打开当前记录，编辑不涉及状态变更。
        () => open({ kind: "edit", item })
      }
    >
      <Pencil aria-hidden />
      编辑
    </Button>
  );
  if (resource === "permission") {
    const status = item.enabled ? "已启用" : "已停用";
    return (
      <>
        {canSetStatus ? (
          <button
            className="permission-status"
            type="button"
            data-enabled={item.enabled}
            aria-label={operation}
            title={operation}
            onClick={confirmStatus}
          >
            <span className="permission-switch" aria-hidden />
            {status}
          </button>
        ) : (
          <Badge tone={item.enabled ? "success" : "neutral"}>{status}</Badge>
        )}
        {edit}
      </>
    );
  }
  return (
    <div className="id-table-actions catalog-actions">
      {edit}
      {"kind" in item && item.kind === "page" && permissions.includes("menu.read") && (
        <Button
          variant="ghost"
          onClick={
            // 查看页面所需动作，目录不能绑定动作。
            () => open({ kind: "requirements", item })
          }
        >
          <ShieldCheck aria-hidden />
          所需动作
        </Button>
      )}
      {canSetStatus && (
        <Button
          className="catalog-status-action"
          data-enabled={item.enabled}
          variant="ghost"
          onClick={confirmStatus}
        >
          {operation}
        </Button>
      )}
    </div>
  );
}

// 当前权限变更即卸载原表单和筛选，不以页面可见性代替读取权限。
export function Catalog<T extends Entry>(props: CatalogProps<T>) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (
    state.status !== "authenticated" ||
    !state.profile.permissions.includes(`${props.resource}.read`)
  )
    return null;
  return <CatalogList key={accessKey(state.profile)} {...props} profile={state.profile} />;
}

// 查询按身份和入口分开，切换时取消旧请求并重置本地搜索。
function CatalogList<T extends Entry>({
  profile,
  resource,
  title: fallbackTitle,
  label,
  load,
  matches,
  Cards,
  cells,
  placeholder,
  headers,
  Fields,
  save,
}: CatalogProps<T> & { profile: Profile }) {
  const active = usePaneActive();
  const queries = useQueryClient();
  const route = resource === "menu" ? "/identity/menus" : "/identity/permissions";
  const title = usePaneTitle() || fallbackTitle;
  const [initial] = useState(
    // 菜单和动作字典各自恢复已授权的入口与状态。
    () => readFilters(route),
  );
  const [client, setClient] = useState<Client>(initial.client ?? "web");
  const [status, setStatus] = useState<NonNullable<TabFilters["status"]>>(initial.status ?? "");
  // 不在浏览器存储中保留检索词或编辑数据。
  useEffect(() => {
    writeFilters(route, { client, status });
  }, [route, client, status]);
  const [search, setSearch] = useState("");
  const [panel, setPanel] = useState<Panel<T>>();
  const [message, setMessage] = useState("");
  const { permissions } = profile;
  const queryKey = ["identity", resource, profile.userId, client];
  const { data, error, isFetching, refetch } = useQuery({
    queryKey,
    enabled: active,
    // 短时切回复用当前列表，用户明确刷新标签时仍读取最新数据。
    staleTime: 5_000,
    refetchOnMount: "always",
    // 查询取消信号贯穿到 HTTP。
    queryFn: ({ signal }) => load(client, signal),
  });
  const items = data ?? [];
  const keyword = search.trim().toLowerCase();
  const filtered = !!keyword || !!status;
  const empty = filtered ? `没有匹配的${label}` : `暂无${label}`;
  const rows = filtered
    ? items.filter(
        // 搜索仅改变显示范围，不缩减编辑时可选的目录。
        (item) =>
          (!keyword || matches(item, keyword)) &&
          (!status || item.enabled === (status === "enabled")),
      )
    : items;
  const hasActions =
    permissions.includes(`${resource}.update`) ||
    permissions.includes(`${resource}.status`) ||
    (resource === "menu" &&
      rows.some(
        // 只读菜单也能查看页面所需动作，目录没有这项入口。
        (item) => "kind" in item && item.kind === "page",
      ));
  // 切换入口清除旧搜索与反馈。
  function changeClient(next: Client) {
    if (next === client) return;
    setClient(next);
    setStatus("");
    setSearch("");
    setMessage("");
  }
  // 打开新面板时清除上次写入的反馈。
  function open(next: Panel<T>) {
    setMessage("");
    setPanel(next);
  }
  // 退出面板后保持列表位置。
  function close() {
    setPanel(undefined);
  }
  // 成功后只重查数据和当前授权，不重放写入。
  function done(result: string) {
    close();
    setMessage(result);
    void queries.invalidateQueries({ queryKey, exact: true });
    if (client === "web") void session.refresh();
  }
  const count = !error && data && (
    <div className="catalog-count id-muted">
      共 {rows.length} 项{label}
    </div>
  );
  const toolbar = (
    <div className="id-toolbar">
      <SearchInput
        placeholder={placeholder}
        value={search}
        onChange={
          // 即时筛选完整列表。
          (event) => setSearch(event.target.value)
        }
      />
      <StatusFilter
        label={`${label}状态`}
        value={status}
        onChange={
          // 启停筛选只在完整列表中进行，不改变网关查询契约。
          (value) => setStatus(value === "enabled" || value === "disabled" ? value : "")
        }
      >
        <option value="">全部状态</option>
        <option value="enabled">已启用</option>
        <option value="disabled">已停用</option>
      </StatusFilter>
      <Button
        aria-label="刷新"
        title="刷新"
        busy={isFetching}
        onClick={
          // 只重查当前入口。
          () => {
            setMessage("");
            void refetch();
          }
        }
      >
        <RefreshCw aria-hidden />
      </Button>
    </div>
  );
  return (
    <section className="id-page catalog-page" data-resource={resource} aria-label={title}>
      <div className="id-panel">
        <PageHeading
          title={title}
          actions={
            permissions.includes(`${resource}.create`) && (
              <Button
                variant="primary"
                disabled={!data || !!error}
                onClick={
                  // 菜单需等待完整的父级选项。
                  () => open({ kind: "create" })
                }
              >
                <Plus aria-hidden />
                新建{label}
              </Button>
            )
          }
        >
          {permissions.includes("mini.manage") && (
            <ClientSwitch client={client} onChange={changeClient} />
          )}
          {Cards && count}
          {Cards && toolbar}
        </PageHeading>
        {message && <Notice tone="success">{message}</Notice>}
        {!Cards && toolbar}
        {error ? (
          <Feedback error={error} />
        ) : Cards ? (
          <Cards
            client={client}
            filter={filtered ? `${status}:${keyword}` : ""}
            rows={rows}
            loading={isFetching}
            empty={empty}
            selectedId={panel?.item?.id}
            actions={
              // 卡片和表格使用相同的编辑及启停确认流程。
              (item) => <CatalogActions item={item} permissions={permissions} open={open} />
            }
          />
        ) : (
          <Table
            label={title}
            headers={[...headers, "状态", ...(hasActions ? ["操作"] : [])]}
            loading={isFetching}
            empty={empty}
          >
            {rows.map(
              // 以编号关联选中记录和抽屉。
              (item) => (
                <tr key={item.id} aria-selected={item.id === panel?.item?.id}>
                  {cells(item, filtered)}
                  <td>
                    <Badge tone={item.enabled ? "success" : "neutral"}>
                      {item.enabled ? "已启用" : "已停用"}
                    </Badge>
                  </td>
                  {hasActions && (
                    <td>
                      <CatalogActions item={item} permissions={permissions} open={open} />
                    </td>
                  )}
                </tr>
              ),
            )}
          </Table>
        )}
        {!Cards && count}
      </div>
      {panel &&
        (panel.kind === "requirements" ? (
          <MenuPermissions client={client} menuId={panel.item.id} onClose={close} />
        ) : (
          <Editor
            panel={panel}
            items={items}
            client={client}
            label={label}
            Fields={Fields}
            save={save}
            close={close}
            done={done}
          />
        ))}
    </section>
  );
}

// 编辑区只接收当前入口的数据和提交操作。
interface EditorProps<T extends Entry> extends Pick<CatalogProps<T>, "label" | "Fields" | "save"> {
  panel: Panel<T>;
  items: T[];
  client: Client;
  close: () => void;
  done: (message: string) => void;
}

// 保留失败表单，只有收到与目标一致的成功回执才关闭。
function Editor<T extends Entry>({
  panel,
  items,
  client,
  label,
  Fields,
  save,
  close,
  done,
}: EditorProps<T>) {
  const editor = useTabForm();
  // 保留进入编辑时的目录选项，返回页面时不要重置已选的上级。
  const [options] = useState(items);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [hint, setHint] = useState("");
  const { item, kind } = panel;
  const disabling = kind === "status" && item.enabled;
  const operation =
    kind === "create" ? "新建" : kind === "edit" ? "编辑" : disabling ? "停用" : "启用";
  const target = item && ("title" in item ? item.title : item.name);
  // 网关写入不重试，表单校验失败则直接显示原因。
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    setError(undefined);
    setHint("");
    try {
      const result =
        kind === "status"
          ? ("kind" in item ? setMenuStatus : setPermissionStatus)(client, item.id, !item.enabled)
          : save(client, new FormData(event.currentTarget), item);
      if (typeof result === "string") {
        setHint(result);
        return;
      }
      setBusy(true);
      await result;
      done(
        kind === "create"
          ? `${label}已创建，当前为停用状态。`
          : kind === "edit"
            ? `${label}已更新。`
            : `已${operation}「${target}」。`,
      );
    } catch (failure) {
      setError(failure);
      setBusy(false);
    }
  }
  return (
    <Drawer
      title={operation + label}
      busy={busy}
      onClose={close}
      description={(client === "web" ? "Web" : "小程序") + (target ? ` · ${target}` : "")}
      footer={
        <>
          <Button onClick={close} disabled={busy}>
            取消
          </Button>
          <Button
            type="submit"
            form={editor.id}
            busy={busy}
            variant={disabling ? "danger" : "primary"}
          >
            {kind === "status" ? `确认${operation}` : kind === "create" ? "创建" : "保存"}
          </Button>
        </>
      }
    >
      <form {...editor} onSubmit={submit} className="id-stack">
        {kind === "status" ? (
          <>
            <div className="id-title">{target}</div>
            <span className="id-code">{item.code}</span>
            <Notice tone={disabling ? "warning" : "info"}>
              {"kind" in item
                ? disabling
                  ? "停用后该菜单将从导航中隐藏，已授予的接口权限会保留。"
                  : "启用后，符合角色授权和页面动作要求的用户可见。"
                : disabling
                  ? "停用后，已获此动作授权的用户将在下次请求时失去该权限。"
                  : "启用后，已授权此动作的角色可重新使用该权限。"}
            </Notice>
          </>
        ) : (
          <fieldset className="id-stack" disabled={busy}>
            <Fields items={options} item={item} />
            {kind === "create" && <Notice>新建{label}默认停用，可稍后在列表中启用。</Notice>}
          </fieldset>
        )}
        {hint && <Notice tone="warning">{hint}</Notice>}
        <Feedback write error={error} />
      </form>
    </Drawer>
  );
}
