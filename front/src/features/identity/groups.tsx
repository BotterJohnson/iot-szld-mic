import { DropdownMenu as Menu } from "radix-ui";
import "./group-role.css";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Ellipsis, Folder, Pencil, Plus, Power, RefreshCw } from "lucide-react";
import { type FormEvent, useEffect, useState, useSyncExternalStore } from "react";
import { accessKey, type Profile, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabForm } from "../../layouts/tab-guard";
import { readFilters, writeFilters } from "../../layouts/tab-storage";
import {
  type Client,
  type Group,
  groupRows,
  listGroups,
  saveGroup,
  setGroupStatus,
} from "./groups-api";
import { Members } from "./groups-members";
import { RoleAssignment } from "./roles-assignment";
import {
  Badge,
  Button,
  ClientSwitch,
  Drawer,
  Feedback,
  Field,
  Notice,
  PageHeading,
  SearchInput,
  Table,
} from "./ui";

// 一个面板只针对一个入口和目标，避免切换操作时沿用旧表单。
type Panel =
  | { kind: "create"; group?: undefined }
  | { kind: "edit" | "status" | "members" | "roles"; group: Group };

// 会话或权限变化立即清除本地筛选、目标和未提交数据。
export default function Groups() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated" || !state.profile.permissions.includes("group.read"))
    return null;
  return <GroupPage key={state.profile.userId} profile={state.profile} />;
}

// 同一账号刷新角色后保留操作反馈，切换账号立即清除。
function GroupPage({ profile }: { profile: Profile }) {
  const [notice, setNotice] = useState("");
  return (
    <GroupList key={accessKey(profile)} profile={profile} notice={notice} setNotice={setNotice} />
  );
}

// 同一账号的反馈独立于随权限重建的组列表。
interface ListProps {
  profile: Profile;
  notice: string;
  setNotice: (value: string) => void;
}

// 按服务端入口加载组树，搜索不改变组树及可选上级。
function GroupList({ profile, notice, setNotice }: ListProps) {
  const active = usePaneActive();
  const queries = useQueryClient();
  const [client, setClient] = useState<Client>(
    // 恢复前由存储层核对当前用户是否仍有目标端权限。
    () => readFilters("/identity/groups").client ?? "web",
  );
  // 只保存用户组所属端，不记录搜索或成员选择。
  useEffect(() => {
    writeFilters("/identity/groups", { client });
  }, [client]);
  const [search, setSearch] = useState("");
  const [panel, setPanel] = useState<Panel>();
  const { permissions } = profile;
  const queryKey = ["groups", profile.userId, client];
  const {
    data = [],
    error,
    isFetching,
    refetch,
  } = useQuery({
    queryKey,
    enabled: active,
    // 短时切回复用当前列表，用户明确刷新标签时仍读取最新数据。
    staleTime: 5_000,
    refetchOnMount: "always",
    // 切换入口或离开页面时撤销查询。
    queryFn: ({ signal }) => listGroups(client, signal),
  });
  const keyword = search.trim().toLowerCase();
  const parents = new Map<string, string>();
  for (const item of data) parents.set(item.id, item.name);
  const rows = groupRows(data).filter(
    // 在当前入口按名称和编码筛选。
    (node) =>
      node.name.toLowerCase().includes(keyword) || node.code.toLowerCase().includes(keyword),
  );
  // 切换入口时重置筛选和上一入口的反馈。
  function change(next: Client) {
    if (client === next) return;
    setClient(next);
    setSearch("");
    setNotice("");
  }
  // 打开前清除已完成的反馈。
  function open(next: Panel) {
    setNotice("");
    setPanel(next);
  }
  // 关闭时丢弃抽屉内的未提交状态。
  function close() {
    setPanel(undefined);
  }
  // 只在写入成功后重新查询人数和组结构。
  function done(message: string) {
    close();
    setNotice(message);
    void queries.invalidateQueries({ queryKey, exact: true });
    // Web 组变动可能影响本人权限，独立复核，不把复核失败当作写入失败。
    if (client === "web" && (panel?.kind === "members" || panel?.kind === "status"))
      void session.refresh();
  }
  return (
    <section className="id-page">
      <div className="id-panel">
        <PageHeading
          title="用户组"
          actions={
            permissions.includes("group.create") && (
              <Button
                variant="primary"
                disabled={!!error || (!data.length && isFetching)}
                onClick={
                  // 仅在组树可用时允许指定上级。
                  () => open({ kind: "create" })
                }
              >
                <Plus />
                新建用户组
              </Button>
            )
          }
        >
          {permissions.includes("mini.manage") && (
            <ClientSwitch client={client} onChange={change} />
          )}
        </PageHeading>
        {notice && <Notice tone="success">{notice}</Notice>}
        <div className="id-toolbar">
          <SearchInput
            placeholder="搜索组名或编码"
            value={search}
            onChange={
              // 直接筛选已加载的完整列表。
              (event) => setSearch(event.target.value)
            }
          />
          <div className="id-actions">
            <span className="id-muted">{rows.length} 个组</span>
            <Button
              aria-label="刷新"
              title="刷新"
              busy={isFetching}
              onClick={
                // 手动回查不重放写入。
                () => {
                  setNotice("");
                  void refetch();
                }
              }
            >
              <RefreshCw />
            </Button>
          </div>
        </div>
        {error ? (
          <Feedback error={error} />
        ) : (
          <Table
            label="用户组"
            headers={["用户组", "编码", "直属成员", "状态", "操作"]}
            loading={isFetching}
            empty={keyword ? "没有匹配的用户组" : "暂无用户组"}
          >
            {rows.map(
              // 按深度缩进，限制最大偏移以保留窄屏空间。
              (group) => (
                <tr key={group.id} aria-selected={panel?.group?.id === group.id}>
                  <td>
                    <div
                      className="gr-name"
                      data-child={group.depth > 0 && !keyword}
                      style={{ marginInlineStart: keyword ? 0 : Math.min(group.depth * 18, 108) }}
                    >
                      <span className="gr-icon">
                        <Folder size={17} aria-hidden />
                      </span>
                      <div>
                        <span className="id-title">{group.name}</span>
                        {(keyword || group.depth > 6) && group.parentId && (
                          <div className="id-muted">上级 · {parents.get(group.parentId)}</div>
                        )}
                      </div>
                    </div>
                  </td>
                  <td className="id-code">{group.code}</td>
                  <td className="gr-count">{group.memberCount} 人</td>
                  <td>
                    <Badge tone={group.enabled ? "success" : "neutral"}>
                      {group.enabled ? "启用" : "停用"}
                    </Badge>
                  </td>
                  <td>
                    <div className="id-table-actions">
                      <Button
                        variant="link"
                        onClick={
                          // 组读取权限包含查看直属成员。
                          () => open({ kind: "members", group })
                        }
                      >
                        成员
                      </Button>
                      {permissions.includes("role.read") && (
                        <Button
                          variant="link"
                          onClick={
                            // 将直接角色与授权交给统一授权面板。
                            () => open({ kind: "roles", group })
                          }
                        >
                          角色
                        </Button>
                      )}
                      {(permissions.includes("group.update") ||
                        permissions.includes("group.status")) && (
                        <Menu.Root modal={false}>
                          <Menu.Trigger asChild>
                            <Button variant="ghost" aria-label={`更多操作 · ${group.name}`}>
                              <Ellipsis />
                            </Button>
                          </Menu.Trigger>
                          <Menu.Content align="end" sideOffset={5} className="popover gr-menu">
                            {permissions.includes("group.update") && (
                              <Menu.Item
                                onSelect={
                                  // 修改资料和上级。
                                  () => open({ kind: "edit", group })
                                }
                              >
                                <Pencil size={15} />
                                编辑
                              </Menu.Item>
                            )}
                            {permissions.includes("group.status") && (
                              <Menu.Item
                                onSelect={
                                  // 启停前展示影响范围。
                                  () => open({ kind: "status", group })
                                }
                              >
                                <Power size={15} />
                                {group.enabled ? "停用" : "启用"}
                              </Menu.Item>
                            )}
                          </Menu.Content>
                        </Menu.Root>
                      )}
                    </div>
                  </td>
                </tr>
              ),
            )}
          </Table>
        )}
      </div>
      {panel?.kind === "roles" ? (
        <RoleAssignment client={client} target="group" targetId={panel.group.id} onClose={close} />
      ) : panel?.kind === "members" ? (
        <Members group={panel.group} permissions={permissions} close={close} done={done} />
      ) : (
        panel && <Editor client={client} nodes={data} panel={panel} close={close} done={done} />
      )}
    </section>
  );
}

// 编辑面板绑定打开时的目标和入口。
interface EditorProps {
  client: Client;
  nodes: Group[];
  panel: Panel;
  close: () => void;
  done: (message: string) => void;
}

// 创建、修改、启停分别按契约提交，不自动重试。
function Editor({ client, nodes, panel, close, done }: EditorProps) {
  const editor = useTabForm();
  // 固定打开时的候选组，避免列表刷新清空已选择的上级。
  const [parents] = useState(nodes);
  const { group, kind } = panel;
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [validation, setValidation] = useState("");
  const status = kind === "status";
  const title = status
    ? group?.enabled
      ? "停用用户组"
      : "启用用户组"
    : group
      ? "编辑用户组"
      : "新建用户组";
  // 表单提交前按后端字符数限制校验，只有创建时发送初始状态。
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const form = new FormData(event.currentTarget);
    const name = String(form.get("name") ?? "").trim();
    const code = String(form.get("code") ?? "").trim();
    const parentId = String(form.get("parentId") ?? "");
    setError(undefined);
    if (!status && (!name || !code || [...name].length > 100 || [...code].length > 64)) {
      setValidation("组名需为 1 至 100 个字符，编码需为 1 至 64 个字符。");
      return;
    }
    setValidation("");
    setBusy(true);
    try {
      if (status && group) await setGroupStatus(client, group.id, !group.enabled);
      else await saveGroup(client, { parentId, code, name }, group?.id, form.has("enabled"));
      done(status ? "用户组状态已更新" : group ? "用户组已更新" : "用户组已创建");
    } catch (reason) {
      setError(reason);
      setBusy(false);
    }
  }
  return (
    <Drawer
      busy={busy}
      title={title}
      description={client === "web" ? "Web" : "小程序"}
      onClose={close}
      footer={
        <>
          <Button disabled={busy} onClick={close}>
            取消
          </Button>
          <Button
            variant={status && group?.enabled ? "danger" : "primary"}
            form={editor.id}
            type="submit"
            busy={busy}
          >
            {status ? title : group ? "保存" : "创建"}
          </Button>
        </>
      }
    >
      <form {...editor} onSubmit={submit}>
        <fieldset className="id-stack" disabled={busy}>
          {status && group ? (
            <Notice tone="warning">
              确认{group.enabled ? "停用" : "启用"}「{group.name}」？该组有 {group.memberCount}{" "}
              名直属成员，组角色授予的权限可能随之改变。
            </Notice>
          ) : (
            <>
              <Field label="用户组名称">
                <input required name="name" defaultValue={group?.name} placeholder="输入组名" />
              </Field>
              <Field label="编码">
                <input required name="code" defaultValue={group?.code} placeholder="输入组编码" />
              </Field>
              <Field label="上级组" hint="组层级仅用于组织成员，角色不随层级继承。">
                <select name="parentId" defaultValue={group?.parentId ?? ""}>
                  <option value="">无上级（根组）</option>
                  {groupRows(parents, group?.id).map(
                    // 上级候选排除自身和全部子孙组，编码用于区分同名组。
                    (node) => (
                      <option key={node.id} value={node.id}>
                        {"　".repeat(Math.min(node.depth, 6))}
                        {node.name} · {node.code}
                      </option>
                    ),
                  )}
                </select>
              </Field>
              {!group && (
                <label className="id-choice">
                  <input type="checkbox" name="enabled" defaultChecked />
                  创建后启用
                </label>
              )}
            </>
          )}
          {validation && <Notice tone="danger">{validation}</Notice>}
          <Feedback error={error} write />
        </fieldset>
      </form>
    </Drawer>
  );
}
