import { DropdownMenu as Menu } from "radix-ui";
import "./group-role.css";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ChevronDown,
  Ellipsis,
  Pencil,
  Plus,
  Power,
  RefreshCw,
  Shield,
  Trash2,
} from "lucide-react";
import { type FormEvent, useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { ApiError, accessKey, type Profile, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabForm } from "../../layouts/tab-guard";
import { readFilters, writeFilters } from "../../layouts/tab-storage";
import { RoleAccess } from "./role-access";
import { RoleScope } from "./role-scope";
import {
  type Client,
  deleteRole,
  filterRoles,
  listRoles,
  type Role,
  saveRole,
  setRoleEnabled,
} from "./roles-api";
import {
  Badge,
  Button,
  ClientSwitch,
  Drawer,
  Feedback,
  Field,
  Notice,
  PageHeading,
  Pagination,
  SearchInput,
  StatusFilter,
  Table,
} from "./ui";

// 创建不需要旧角色，其他操作固定目标，防止翻页后按行号误操作。
type Editing =
  { kind: "create"; role?: undefined } | { kind: "edit" | "status" | "delete"; role: Role };

// 授权由各自的独立抽屉处理，与基本资料互斥。
type Panel =
  | Editing
  | { kind: "menus"; role: Role }
  | { kind: "permissions"; role: Role }
  | { kind: "devices"; role: Role }
  | { kind: "fields"; role: Role };

const grants = [
  ["menus", "菜单", "menu.read"],
  ["permissions", "动作", "permission.read"],
  ["devices", "设备范围", "device_scope.read"],
  ["fields", "字段", "field_scope.read"],
] as const;
const scopeLabels = { none: "无设备", selected: "指定设备", all: "全部设备" };
const pageSize = 20;

// 读取角色需要独立动作权限，身份或权限变化即重建整个页面。
export default function Roles() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated" || !state.profile.permissions.includes("role.read"))
    return null;
  return <RolePage key={state.profile.userId} profile={state.profile} />;
}

// 复核权限会重建列表，同一账号刚完成的操作仍应显示成功反馈。
function RolePage({ profile }: { profile: Profile }) {
  const [notice, setNotice] = useState("");
  return (
    <RoleList key={accessKey(profile)} profile={profile} notice={notice} setNotice={setNotice} />
  );
}

// 操作反馈的生命周期仅随登录账号变化。
interface RoleListProps {
  profile: Profile;
  notice: string;
  setNotice: (message: string) => void;
}

// 每个入口独立查询，过滤条件和当前页在抽屉打开期间保持不变。
function RoleList({ profile, notice, setNotice }: RoleListProps) {
  const active = usePaneActive();
  const queries = useQueryClient();
  const [initial] = useState(
    // 首次渲染即选定已授权入口，避免先查询错误的客户端。
    () => readFilters("/identity/roles"),
  );
  const [client, setClient] = useState<Client>(initial.client ?? "web");
  const [keyword, setKeyword] = useState("");
  const [status, setStatus] = useState(initial.status ?? "");
  const [page, setPage] = useState(initial.page ?? 1);
  const [panel, setPanel] = useState<Panel>();
  const { permissions } = profile;
  const queryKey = useMemo(
    // 将读取、取消与保存后回查限定在同一账号和客户端。
    () => ["roles", profile.userId, client],
    [profile.userId, client],
  );
  const {
    data = [],
    error,
    isFetching,
  } = useQuery({
    queryKey,
    enabled: active,
    // 短时切回复用当前列表，用户明确刷新标签时仍读取最新数据。
    staleTime: 5_000,
    refetchOnMount: "always",
    // 快速切换客户端时停止旧入口的后续分页。
    queryFn: ({ signal }) => listRoles(client, signal),
  });
  // 切到后台时停止多页串行读取，已提交的角色变更继续等待回执。
  useEffect(() => {
    if (!active) void queries.cancelQueries({ queryKey, exact: true });
  }, [active, queries, queryKey]);
  const rows = filterRoles(data, keyword, status);
  const current = Math.min(page, Math.max(1, Math.ceil(rows.length / pageSize)));
  const storedPage = keyword.trim() ? 1 : page;
  // 自由文本及其结果页码只在当前标签内保留。
  useEffect(() => {
    writeFilters("/identity/roles", { client, status, page: storedPage });
  }, [client, status, storedPage]);
  const visibleGrants = grants.filter(
    // 查看权限独立控制授权入口，保存权限由对应面板核验。
    ([, , permission]) => permissions.includes(permission),
  );
  const canEdit = permissions.includes("role.update");
  const canStatus = permissions.includes("role.status");
  const canDelete = permissions.includes("role.delete");
  const operations = canEdit || canStatus || canDelete;
  const headers = ["角色", "说明", "状态", "设备范围"];
  if (visibleGrants.length || operations) headers.push("操作");
  // 切换入口时清空之前的筛选和成功提示。
  function switchClient(next: Client) {
    if (client === next) return;
    setClient(next);
    setKeyword("");
    setStatus("");
    setPage(1);
    setNotice("");
  }
  // 保存本次操作意图，不按选中行序号定位。
  function open(next: Panel) {
    setNotice("");
    setPanel(next);
  }
  // 关闭普通抽屉不丢失列表的筛选和滚动位置。
  function close() {
    setPanel(undefined);
  }
  // 设备范围变化或写入待核实时主动重新读取角色信息。
  function refresh() {
    close();
    setNotice("");
    void queries.invalidateQueries({ queryKey, exact: true });
  }
  // 仅在收到正确目标的成功响应时提示完成。
  function saved(message: string) {
    close();
    setNotice(message);
    // 后台收到成功回执时只标记过期，下次激活再回查。
    void queries.invalidateQueries({ queryKey, exact: true });
  }
  return (
    <section className="id-page">
      <div className="id-panel">
        <PageHeading
          title="角色管理"
          actions={
            permissions.includes("role.create") && (
              <Button
                variant="primary"
                onClick={
                  // 新建时固定当前入口。
                  () => open({ kind: "create" })
                }
              >
                <Plus />
                新建角色
              </Button>
            )
          }
        >
          {permissions.includes("mini.manage") && (
            <ClientSwitch client={client} onChange={switchClient} />
          )}
        </PageHeading>
        {notice && <Notice tone="success">{notice}</Notice>}
        <div className="id-toolbar">
          <SearchInput
            placeholder="搜索角色名称或编码"
            value={keyword}
            onChange={
              // 搜索覆盖当前入口的全部角色。
              (event) => {
                setKeyword(event.target.value);
                setPage(1);
              }
            }
          />
          <StatusFilter
            label="角色状态"
            value={status}
            onChange={
              // 更改状态后从第一页开始查看。
              (value) => {
                setStatus(value === "enabled" || value === "disabled" ? value : "");
                setPage(1);
              }
            }
          >
            <option value="">全部状态</option>
            <option value="enabled">启用</option>
            <option value="disabled">停用</option>
          </StatusFilter>
          <div className="id-actions">
            <Button onClick={refresh} aria-label="刷新" title="刷新" busy={isFetching}>
              <RefreshCw />
            </Button>
          </div>
        </div>
        <Feedback error={error} />
        {!error && (
          <>
            <Table
              label="角色列表"
              headers={headers}
              loading={isFetching}
              empty={keyword || status ? "没有符合条件的角色" : "暂无角色"}
            >
              {rows.slice((current - 1) * pageSize, current * pageSize).map(
                // 每个目标独立显示状态、范围和有权执行的操作。
                (role) => (
                  <tr key={role.id} aria-selected={panel?.role?.id === role.id}>
                    <td>
                      <div className="gr-name">
                        <span className="gr-icon">
                          <Shield size={16} aria-hidden="true" />
                        </span>
                        <div className="min-w-0 wrap-anywhere">
                          <div className="id-title">{role.name}</div>
                          <div className="id-muted id-code">{role.code}</div>
                        </div>
                      </div>
                    </td>
                    <td>
                      <div
                        className="id-muted line-clamp-2 max-w-60 wrap-anywhere"
                        title={role.description}
                      >
                        {role.description || "—"}
                      </div>
                    </td>
                    <td>
                      <Badge tone={role.enabled ? "success" : "neutral"}>
                        {role.enabled ? "启用" : "停用"}
                      </Badge>
                    </td>
                    <td>{scopeLabels[role.deviceScope]}</td>
                    {(visibleGrants.length > 0 || operations) && (
                      <td>
                        <div className="id-table-actions">
                          {visibleGrants.length > 0 && (
                            <Menu.Root modal={false}>
                              <Menu.Trigger asChild>
                                <Button variant="link">
                                  授权
                                  <ChevronDown />
                                </Button>
                              </Menu.Trigger>
                              <Menu.Content className="popover gr-menu" align="end" sideOffset={5}>
                                {visibleGrants.map(
                                  // 只显示具有读取权限的授权入口。
                                  ([kind, label]) => (
                                    <Menu.Item
                                      key={kind}
                                      onSelect={
                                        // 固定本次授权的角色和类别。
                                        () => open({ kind, role })
                                      }
                                    >
                                      {label}
                                    </Menu.Item>
                                  ),
                                )}
                              </Menu.Content>
                            </Menu.Root>
                          )}
                          {operations && (
                            <Menu.Root modal={false}>
                              <Menu.Trigger asChild>
                                <Button variant="ghost" aria-label={`更多操作 · ${role.name}`}>
                                  <Ellipsis />
                                </Button>
                              </Menu.Trigger>
                              <Menu.Content className="popover gr-menu" align="end" sideOffset={5}>
                                {canEdit && (
                                  <Menu.Item
                                    onSelect={
                                      // 编辑当前角色的基本信息。
                                      () => open({ kind: "edit", role })
                                    }
                                  >
                                    <Pencil size={15} />
                                    编辑
                                  </Menu.Item>
                                )}
                                {canStatus && (
                                  <Menu.Item
                                    onSelect={
                                      // 展示启停确认和影响范围。
                                      () => open({ kind: "status", role })
                                    }
                                  >
                                    <Power size={15} />
                                    {role.enabled ? "停用" : "启用"}
                                  </Menu.Item>
                                )}
                                {canDelete && (
                                  <Menu.Item
                                    className="gr-delete"
                                    onSelect={
                                      // 删除必须经独立的确认面板。
                                      () => open({ kind: "delete", role })
                                    }
                                  >
                                    <Trash2 size={15} />
                                    删除
                                  </Menu.Item>
                                )}
                              </Menu.Content>
                            </Menu.Root>
                          )}
                        </div>
                      </td>
                    )}
                  </tr>
                ),
              )}
            </Table>
            <Pagination page={current} pageSize={pageSize} total={rows.length} onChange={setPage} />
          </>
        )}
      </div>
      {panel &&
        (panel.kind === "menus" || panel.kind === "permissions" ? (
          <RoleAccess client={client} roleId={panel.role.id} kind={panel.kind} onClose={close} />
        ) : panel.kind === "devices" || panel.kind === "fields" ? (
          <RoleScope
            client={client}
            roleId={panel.role.id}
            kind={panel.kind}
            onClose={panel.kind === "devices" ? refresh : close}
          />
        ) : (
          <RoleEditor
            client={client}
            action={panel}
            onClose={close}
            onCheck={refresh}
            onSaved={saved}
          />
        ))}
    </section>
  );
}

// 基础资料表单与高影响操作共用抽屉，操作范围始终可见。
interface EditorProps {
  client: Client;
  action: Editing;
  onClose: () => void;
  onSaved: (message: string) => void;
  onCheck: () => void;
}

// 写操作仅响应一次明确提交，未知结果时先刷新核对。
function RoleEditor({ client, action, onClose, onSaved, onCheck }: EditorProps) {
  const editor = useTabForm();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<unknown>();
  const [warning, setWarning] = useState("");
  const { role, kind } = action;
  const edit = kind === "edit" || kind === "create";
  const title =
    kind === "create"
      ? "新建角色"
      : kind === "edit"
        ? "编辑角色"
        : kind === "delete"
          ? "删除角色"
          : role?.enabled
            ? "停用角色"
            : "启用角色";
  const danger = kind === "delete" || (kind === "status" && role?.enabled);
  const check = !!failure && (!(failure instanceof ApiError) || failure.status !== 400);
  // 从原生表单提取白名单字段，禁用状态仅在创建时发送。
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || check) return;
    const form = new FormData(event.currentTarget);
    const name = String(form.get("name") ?? "").trim();
    const code = String(form.get("code") ?? "").trim();
    const description = String(form.get("description") ?? "");
    if (edit && (!name || !code || [...code].length > 64 || [...name].length > 100)) {
      setWarning("请填写角色名称和编码，名称最多 100 个字符，编码最多 64 个字符。");
      return;
    }
    setWarning("");
    setFailure(undefined);
    setBusy(true);
    try {
      if (kind === "delete") {
        await deleteRole(client, role.id);
        onSaved(`已删除「${role.name}」`);
      } else if (kind === "status") {
        await setRoleEnabled(client, role.id, !role.enabled);
        onSaved(`已${role.enabled ? "停用" : "启用"}「${role.name}」`);
      } else {
        await saveRole(
          client,
          {
            name,
            code,
            description: description || role?.description !== undefined ? description : undefined,
          },
          role ? { id: role.id } : { enabled: form.has("enabled") },
        );
        onSaved(`已${role ? "更新" : "创建"}「${name}」`);
      }
    } catch (reason) {
      setFailure(reason);
    } finally {
      setBusy(false);
    }
  }
  return (
    <Drawer
      title={title}
      description={`${client === "mini" ? "小程序" : "Web"} · ${role ? `${role.name}（${role.code}）` : "初始设备范围为无设备"}`}
      busy={busy}
      onClose={onClose}
      footer={
        <>
          <Button disabled={busy} onClick={onClose}>
            取消
          </Button>
          {check ? (
            <Button onClick={onCheck}>刷新核对</Button>
          ) : (
            <Button
              type="submit"
              form={editor.id}
              variant={danger ? "danger" : "primary"}
              busy={busy}
            >
              {edit ? (kind === "create" ? "创建角色" : "保存修改") : title}
            </Button>
          )}
        </>
      }
    >
      <form {...editor} onSubmit={submit} className="id-stack">
        {edit ? (
          <fieldset className="id-stack" disabled={busy || check}>
            <Field label="角色名称">
              <input name="name" required defaultValue={role?.name} placeholder="例如，设备运维" />
            </Field>
            <Field label="角色编码" hint="同一入口下的编码需唯一，最多 64 个字符。">
              <input
                name="code"
                required
                defaultValue={role?.code}
                placeholder="例如，device_ops"
              />
            </Field>
            <Field label="角色说明">
              <textarea
                name="description"
                rows={4}
                defaultValue={role?.description}
                placeholder="选填，说明角色职责和适用范围"
              />
            </Field>
            {!role && (
              <label className="id-choice">
                <input name="enabled" type="checkbox" />
                创建后立即启用
              </label>
            )}
          </fieldset>
        ) : (
          <Notice tone={danger ? "warning" : "info"}>
            {kind === "delete"
              ? "仅能删除没有关联的角色。删除后无法恢复。"
              : role?.enabled
                ? "停用后，用户将失去这个角色提供的权限。通过其他角色获得的权限仍然有效。"
                : "启用后，已绑定的用户和用户组将重新获得这个角色提供的权限。"}
          </Notice>
        )}
        {warning && <Notice tone="warning">{warning}</Notice>}
        <Feedback error={failure} write />
      </form>
    </Drawer>
  );
}
