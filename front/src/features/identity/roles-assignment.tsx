import { Shield } from "lucide-react";
import "./group-role.css";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabGuard } from "../../layouts/tab-guard";
import {
  type Assignment,
  directIds,
  filterRoles,
  listRoles,
  readBindings,
  replaceDirectRoles,
  sameRoles,
} from "./roles-api";
import { Badge, Button, Drawer, Feedback, Notice, Pagination, SearchInput } from "./ui";

// 账号和用户组页面通过目标编号独立打开分配抽屉。
interface Props extends Assignment {
  onClose: () => void;
}

// 权限或目标变化时重新读取，不能沿用前一个目标的草稿。
export function RoleAssignment(props: Props) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const { permissions, userId } = state.profile;
  if (
    !permissions.includes("role.read") ||
    (props.client === "mini" && !permissions.includes("mini.manage"))
  ) {
    return (
      <Drawer title="角色分配" onClose={props.onClose}>
        <Notice tone="warning">没有查看角色的权限</Notice>
      </Drawer>
    );
  }
  const identity = [userId, permissions, props.client, props.target, props.targetId];
  return (
    <AssignmentDrawer
      key={JSON.stringify(identity)}
      {...props}
      writable={permissions.includes("role.assign")}
    />
  );
}

const pageSize = 12;

// 绑定关系和候选列表共同构成一个快照。只响应主动刷新，避免焦点切换覆盖未提交草稿。
function AssignmentDrawer({
  onClose,
  writable,
  client,
  target,
  targetId,
}: Props & { writable: boolean }) {
  const active = usePaneActive();
  const queries = useQueryClient();
  const subject = useMemo(
    // 查询与取消只针对指定客户端下的当前用户或组。
    () => ({ client, target, targetId }),
    [client, target, targetId],
  );
  const [keyword, setKeyword] = useState("");
  const [page, setPage] = useState(1);
  const [onlyDirect, setOnlyDirect] = useState(false);
  const [draft, setDraft] = useState<Set<string>>();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<unknown>();
  const preflight = useRef<AbortController | null>(null);
  // 关闭页面后取消尚未结束的提交前核对。
  useEffect(() => {
    // 写入开始后交由会话层处理，禁止重放。
    return () => preflight.current?.abort();
  }, []);
  const { data, error, isFetching, refetch } = useQuery({
    queryKey: ["role-assignment", subject],
    // 切回标签时保留原直授快照，提交前仍单独向服务端复核。
    enabled: active,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    // 保留完整绑定，即使角色不出现在当前候选页也可回填。
    queryFn: async ({ signal }) => {
      const [bindings, catalog] = await Promise.all([
        readBindings(subject, signal),
        listRoles(subject.client, signal),
      ]);
      const all = new Map<string, (typeof catalog)[number]>();
      for (const role of catalog) all.set(role.id, role);
      for (const binding of bindings) all.set(binding.role.id, binding.role);
      return { bindings, roles: [...all.values()], initial: directIds(bindings) };
    },
  });
  const initial = data?.initial ?? new Set<string>();
  // 仅停止未完成的候选分页和绑定查询，保留已加载的授权快照与提交链路。
  useEffect(() => {
    if (!active)
      void queries.cancelQueries({ queryKey: ["role-assignment", subject], exact: true });
  }, [active, queries, subject]);
  const selected = draft ?? initial;
  const changed = !sameRoles(selected, initial);
  useTabGuard(writable && changed, false);
  const directRoles = [];
  const sources = [];
  const added: string[] = [];
  const removed: string[] = [];
  // 变更摘要以全部角色为准，始终包含其他分页和筛选外的变更。
  for (const role of data?.roles ?? []) {
    if (selected.has(role.id)) {
      directRoles.push(role);
      if (!initial.has(role.id)) added.push(`${role.name}（${role.code}）`);
    } else if (initial.has(role.id)) removed.push(`${role.name}（${role.code}）`);
  }
  for (const item of data?.bindings ?? []) if (item.groups.length) sources.push(item);
  const filtered = filterRoles(onlyDirect ? directRoles : (data?.roles ?? []), keyword);
  const current = Math.min(page, Math.max(1, Math.ceil(filtered.length / pageSize)));
  const blocked = busy || isFetching || !!failure || !!error;
  // 只有用户主动刷新时丢弃未确认结果与草稿，重新构造快照。
  function reload() {
    setFailure(undefined);
    setDraft(undefined);
    setPage(1);
    void refetch();
  }
  // 保存完整直接集合，清空时明确提示影响。
  async function save() {
    if (!writable || !data || !changed || blocked || selected.size > 100 || preflight.current)
      return;
    const controller = new AbortController();
    preflight.current = controller;
    setBusy(true);
    try {
      await replaceDirectRoles(subject, initial, selected, controller.signal);
      if (!controller.signal.aborted) onClose();
    } catch (reason) {
      setFailure(reason);
    } finally {
      preflight.current = null;
      setBusy(false);
    }
  }
  const isUser = subject.target === "user";
  return (
    <Drawer
      title={writable ? "角色分配" : "查看角色"}
      description={`${subject.client === "web" ? "Web" : "小程序"} · ${isUser ? "用户" : "用户组"} ${subject.targetId}`}
      onClose={onClose}
      busy={busy}
      footer={
        <>
          <Button disabled={busy} onClick={onClose}>
            {writable ? "取消" : "关闭"}
          </Button>
          {writable && (
            <Button
              variant={selected.size === 0 && changed ? "danger" : "primary"}
              busy={busy}
              disabled={!data || !changed || blocked || selected.size > 100}
              onClick={save}
            >
              {selected.size === 0 && changed ? "清空直接角色" : "保存分配"}
            </Button>
          )}
        </>
      }
    >
      <div className="id-stack">
        <Feedback error={error} />
        <Feedback error={failure} write />
        {(error || !!failure) && (
          <Button onClick={reload} busy={isFetching}>
            刷新核对
          </Button>
        )}
        {isFetching && <p role="status">正在读取角色…</p>}
        {data && !error && (
          <>
            <div className="id-row">
              <h3 className="id-title">直接分配</h3>
              <Badge tone={selected.size > 100 ? "danger" : "info"}>{selected.size} / 100</Badge>
            </div>
            {changed && (
              <Notice tone={selected.size === 0 || selected.size > 100 ? "warning" : "info"}>
                {selected.size > 100
                  ? "直接分配不能超过 100 个角色。"
                  : selected.size === 0
                    ? "将移除全部直接角色。"
                    : `保存后直接分配 ${selected.size} 个角色。`}
                {isUser ? "用户组授权不受影响。" : "变更将影响这个组的直属成员。"}
                <div className="max-h-28 overflow-auto">
                  {!!added.length && (
                    <p>
                      新增 {added.length} 项 · {added.join("、")}
                    </p>
                  )}
                  {!!removed.length && (
                    <p>
                      移除 {removed.length} 项 · {removed.join("、")}
                    </p>
                  )}
                </div>
              </Notice>
            )}
            <div className="id-toolbar">
              <SearchInput
                placeholder="搜索角色名称或编码"
                value={keyword}
                onChange={
                  // 搜索不改变已勾选集合。
                  (event) => {
                    setKeyword(event.target.value);
                    setPage(1);
                  }
                }
              />
              <label className="id-choice">
                <input
                  type="checkbox"
                  checked={onlyDirect}
                  onChange={
                    // 收窄到跨页选择，便于提交前核对。
                    (event) => {
                      setOnlyDirect(event.target.checked);
                      setPage(1);
                    }
                  }
                />
                只看已选
              </label>
            </div>
            <div className="gr-picks">
              {!filtered.length && <p className="id-muted py-4">没有符合条件的角色</p>}
              {filtered.slice((current - 1) * pageSize, current * pageSize).map(
                // 已绑定的停用角色可移除和撤销移除，不允许新增停用角色。
                (role) => (
                  <label key={role.id} className="id-choice gr-pick">
                    <input
                      type="checkbox"
                      checked={selected.has(role.id)}
                      disabled={
                        !writable ||
                        blocked ||
                        (!role.enabled && !initial.has(role.id)) ||
                        (!selected.has(role.id) && selected.size >= 100)
                      }
                      onChange={
                        // 修改单个编号，保留未显示的直接角色。
                        (event) => {
                          const next = new Set(selected);
                          if (event.target.checked) next.add(role.id);
                          else next.delete(role.id);
                          setDraft(next);
                        }
                      }
                    />
                    <span className="gr-icon">
                      <Shield size={16} aria-hidden />
                    </span>
                    <span className="gr-label">
                      {role.name}
                      <span className="id-muted block">{role.code}</span>
                    </span>
                    {!role.enabled && <Badge>停用</Badge>}
                  </label>
                ),
              )}
            </div>
            {filtered.length > pageSize && (
              <Pagination
                page={current}
                pageSize={pageSize}
                total={filtered.length}
                onChange={setPage}
              />
            )}
            {isUser && (
              <section className="id-stack">
                <div>
                  <h3 className="id-title">用户组授权</h3>
                  <p className="id-muted">
                    随组成员关系生效。移除直授后，仍可能通过启用的组获得同一角色。
                  </p>
                </div>
                {!sources.length && <p className="id-muted">暂无用户组授权</p>}
                {sources.map(
                  // 每个来源独立显示状态，同一角色可能也有直授。
                  ({ role, groups }) => (
                    <div key={role.id}>
                      <div className="id-row">
                        {role.name} <span className="id-muted">{role.code}</span>
                        {!role.enabled && <Badge>角色停用</Badge>}
                      </div>
                      <div className="id-row">
                        {groups.map(
                          // 即便用户组停用也保留来源记录。
                          (group) => (
                            <Badge key={group.groupId} tone={group.enabled ? "info" : "neutral"}>
                              {group.groupName}
                              {group.enabled ? "" : " · 组停用"}
                            </Badge>
                          ),
                        )}
                      </div>
                    </div>
                  ),
                )}
              </section>
            )}
          </>
        )}
      </div>
    </Drawer>
  );
}
